const fs = require('fs');
const path = require('path');
const { Connection, Keypair, PublicKey, SystemProgram, TransactionMessage, LAMPORTS_PER_SOL } = require('@solana/web3.js');
const multisig = require('@sqds/multisig');

// Canonical repo root; çalışma dizinine bağımlı değil.
const MIOS_ROOT = path.resolve(__dirname, '..');

// Kural dışı path değil; USERPROFILE yoksa MIOS_ROOT parent (Windows profile / WSL mount) kullan.
const USERPROFILE = process.env.USERPROFILE || path.resolve(MIOS_ROOT, '..');
const CONFIG_DIR = process.env.MIOS_KEYPAIR_DIR || path.join(USERPROFILE, '.config', 'solana');

const RPC = process.env.SOLANA_RPC_URL || 'https://api.devnet.solana.com';
const PROGRAM_ID = new PublicKey('SQDS4ep65T869zMMBKyuUq6aD6EgTu8psMjkvj52pCf');

function loadKeypair(name) {
  const filePath = path.join(CONFIG_DIR, `${name}.json`);
  const secret = JSON.parse(fs.readFileSync(filePath, 'utf8'));
  return Keypair.fromSecretKey(Uint8Array.from(secret));
}

async function confirm(connection, signature) {
  const latest = await connection.getLatestBlockhash('confirmed');
  await connection.confirmTransaction({ signature, blockhash: latest.blockhash, lastValidBlockHeight: latest.lastValidBlockHeight }, 'confirmed');
}

async function sendAndConfirm(connection, tx, signers) {
  tx.sign(signers);
  const raw = tx.serialize();
  const sig = await connection.sendRawTransaction(raw, { skipPreflight: false, preflightCommitment: 'confirmed' });
  await confirm(connection, sig);
  const status = await connection.getSignatureStatus(sig);
  return { signature: sig, status };
}

async function main() {
  const connection = new Connection(RPC, 'confirmed');
  const creator = loadKeypair('id'); // EAAC
  const memberB = loadKeypair('id_member_b');
  const createKey = loadKeypair('id_createkey');

  const [multisigPda] = multisig.getMultisigPda({ createKey: createKey.publicKey, programId: PROGRAM_ID });
  const [vaultPda] = multisig.getVaultPda({ multisigPda, index: 0, programId: PROGRAM_ID });

  const multisigAccount = await multisig.accounts.Multisig.fromAccountAddress(connection, multisigPda);
  const currentTxIndex = Number(multisigAccount.transactionIndex);

  // Mevcut PDA/proposal/transaction state'i oku; gereksiz P0/P1 yeniden oluşturma.
  const isP1Done = currentTxIndex > 0;
  const useTxIndex = isP1Done ? currentTxIndex : 1;
  const txIndex = BigInt(useTxIndex);

  const [transactionPda] = multisig.getTransactionPda({ multisigPda, index: useTxIndex, programId: PROGRAM_ID });
  const [proposalPda] = multisig.getProposalPda({ multisigPda, transactionIndex: txIndex, programId: PROGRAM_ID });

  const [vaultBalance, destinationBalance, multisigInfo, proposal, transactionInfo, rentExempt] = await Promise.all([
    connection.getBalance(vaultPda),
    connection.getBalance(memberB.publicKey),
    connection.getAccountInfo(multisigPda, 'finalized'),
    multisig.accounts.Proposal.fromAccountAddress(connection, proposalPda).catch(() => null),
    connection.getAccountInfo(transactionPda, 'finalized'),
    connection.getMinimumBalanceForRentExemption(0),
  ]);

  const diagnosis = {
    A_path_config: {
      mios_root: MIOS_ROOT,
      config_dir: CONFIG_DIR,
      path_root_cause: process.env.USERPROFILE ? 'USERPROFILE set (Windows)' : 'USERPROFILE undefined (WSL), MIOS_ROOT parent fallback',
    },
    B_keypair_status: {
      creator: { public_key: creator.publicKey.toBase58() },
      member_b: { public_key: memberB.publicKey.toBase58() },
      create_key: { public_key: createKey.publicKey.toBase58() },
    },
    C_existing_p0_p1_evidence: {
      multisig_pda: multisigPda.toBase58(),
      multisig_exists: multisigInfo !== null,
      multisig_owner: multisigInfo?.owner?.toBase58(),
      multisig_lamports: multisigInfo?.lamports,
      transaction_pda: transactionPda.toBase58(),
      transaction_exists: transactionInfo !== null,
      proposal_pda: proposalPda.toBase58(),
      proposal_status: proposal?.status?.__kind || 'MISSING',
      threshold: Number(proposal?.approved?.length || 0),
      current_transaction_index: currentTxIndex,
    },
    D_vault_pda_derivation: {
      vault_pda: vaultPda.toBase58(),
      vault_pda_exists: vaultBalance > 0,
    },
    E_vault_funding: {
      vault_balance_lamports: vaultBalance,
      destination_balance_lamports: destinationBalance,
      rent_exempt_0_bytes: rentExempt,
      minimum_needed_to_transfer_1_lamport: rentExempt + 1,
      faucet_status: 'NOT_ATTEMPTED',
    },
  };

  console.log(JSON.stringify(diagnosis, null, 2));

  // Vault transaction message: 1 lamport transfer from vault to memberB
  const transferIx = SystemProgram.transfer({
    fromPubkey: vaultPda,
    toPubkey: memberB.publicKey,
    lamports: 1,
  });

  const innerMessage = new TransactionMessage({
    payerKey: vaultPda,
    recentBlockhash: '11111111111111111111111111111111',
    instructions: [transferIx],
  });

  const blockhash = (await connection.getLatestBlockhash('confirmed')).blockhash;

  // P0/P1 yoksa oluştur, varsa tekrar işlem üretme.
  if (!isP1Done) {
    console.log('P0/P1 mevcut değil, oluşturuluyor...');

    const vaultTx = multisig.transactions.vaultTransactionCreate({
      blockhash,
      feePayer: creator.publicKey,
      multisigPda,
      transactionIndex: txIndex,
      creator: creator.publicKey,
      rentPayer: creator.publicKey,
      vaultIndex: 0,
      ephemeralSigners: 0,
      transactionMessage: innerMessage,
      programId: PROGRAM_ID,
    });
    const v1 = await sendAndConfirm(connection, vaultTx, [creator]);
    if (v1.status.value?.err) throw new Error(`vaultTransactionCreate failed: ${JSON.stringify(v1.status.value.err)}`);
    console.log(`vaultTransactionCreate: ${v1.signature}`);

    const proposalTx = multisig.transactions.proposalCreate({
      blockhash,
      feePayer: creator.publicKey,
      multisigPda,
      transactionIndex: txIndex,
      creator: creator.publicKey,
      rentPayer: creator.publicKey,
      draft: false,
      programId: PROGRAM_ID,
    });
    const v2 = await sendAndConfirm(connection, proposalTx, [creator]);
    if (v2.status.value?.err) throw new Error(`proposalCreate failed: ${JSON.stringify(v2.status.value.err)}`);
    console.log(`proposalCreate: ${v2.signature}`);

    const approve1Tx = multisig.transactions.proposalApprove({
      blockhash,
      feePayer: creator.publicKey,
      multisigPda,
      transactionIndex: txIndex,
      member: creator.publicKey,
      programId: PROGRAM_ID,
    });
    const v3 = await sendAndConfirm(connection, approve1Tx, [creator]);
    if (v3.status.value?.err) throw new Error(`approve1 failed: ${JSON.stringify(v3.status.value.err)}`);
    console.log(`approve #1: ${v3.signature}`);

    const approve2Tx = multisig.transactions.proposalApprove({
      blockhash,
      feePayer: creator.publicKey,
      multisigPda,
      transactionIndex: txIndex,
      member: memberB.publicKey,
      programId: PROGRAM_ID,
    });
    const v4 = await sendAndConfirm(connection, approve2Tx, [memberB, creator]);
    if (v4.status.value?.err) throw new Error(`approve2 failed: ${JSON.stringify(v4.status.value.err)}`);
    console.log(`approve #2: ${v4.signature}`);
  } else {
    console.log('P0/P1 mevcut; tekrar transaction üretilmiyor.');
  }

  // P2: vaultTransactionExecute simulate
  const executeTx = await multisig.transactions.vaultTransactionExecute({
    connection,
    blockhash,
    feePayer: creator.publicKey,
    multisigPda,
    transactionIndex: txIndex,
    member: memberB.publicKey,
    programId: PROGRAM_ID,
  });
  executeTx.sign([memberB, creator]);
  const sim = await connection.simulateTransaction(executeTx, { commitment: 'confirmed', replaceRecentBlockhash: false });

  const report = {
    F_p2_execution_status: sim.value.err ? 'SIMULATION_FAILED' : 'SIMULATION_PASS',
    G_broadcast: 'NO',
    H_finalized_signature: 'N/A',
    I_destination_state: 'NOT_CHANGED',
    J_cfel_evidence: 'NOT_CREATED',
    K_simulation_details: {
      transaction_index: useTxIndex,
      err: sim.value.err,
      logs: sim.value.logs,
      unitsConsumed: sim.value.unitsConsumed,
    },
  };

  console.log(JSON.stringify(report, null, 2));
}

main().catch(e => { console.error(e); process.exit(1); });
