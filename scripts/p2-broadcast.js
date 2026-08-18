const fs = require('fs');
const path = require('path');
const { Connection, Keypair, PublicKey } = require('@solana/web3.js');
const multisig = require('@sqds/multisig');

const MIOS_ROOT = path.resolve(__dirname, '..');
const USERPROFILE = process.env.USERPROFILE || path.resolve(MIOS_ROOT, '..');
const CONFIG_DIR = process.env.MIOS_KEYPAIR_DIR || path.join(USERPROFILE, '.config', 'solana');

const RPC = process.env.SOLANA_RPC_URL || 'https://api.devnet.solana.com';
const PROGRAM_ID = new PublicKey('SQDS4ep65T869zMMBKyuUq6aD6EgTu8psMjkvj52pCf');

function loadKeypair(name) {
  const filePath = path.join(CONFIG_DIR, `${name}.json`);
  const secret = JSON.parse(fs.readFileSync(filePath, 'utf8'));
  return Keypair.fromSecretKey(Uint8Array.from(secret));
}

async function main() {
  const connection = new Connection(RPC, 'confirmed');
  const creator = loadKeypair('id');
  const memberB = loadKeypair('id_member_b');
  const createKey = loadKeypair('id_createkey');

  const [multisigPda] = multisig.getMultisigPda({ createKey: createKey.publicKey, programId: PROGRAM_ID });
  const [vaultPda] = multisig.getVaultPda({ multisigPda, index: 0, programId: PROGRAM_ID });
  const txIndex = BigInt(1);
  const [transactionPda] = multisig.getTransactionPda({ multisigPda, index: 1, programId: PROGRAM_ID });
  const [proposalPda] = multisig.getProposalPda({ multisigPda, transactionIndex: txIndex, programId: PROGRAM_ID });

  const destination = memberB.publicKey;

  const pre = await connection.getBalance(destination);
  const preVault = await connection.getBalance(vaultPda);

  const blockhash = (await connection.getLatestBlockhash('confirmed')).blockhash;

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

  const sig = await connection.sendRawTransaction(executeTx.serialize(), { skipPreflight: false, preflightCommitment: 'confirmed' });
  const latest = await connection.getLatestBlockhash('confirmed');
  await connection.confirmTransaction({ signature: sig, blockhash: latest.blockhash, lastValidBlockHeight: latest.lastValidBlockHeight }, 'confirmed');

  const status = await connection.getSignatureStatus(sig);
  const txInfo = await connection.getTransaction(sig, { commitment: 'finalized' }).catch(() => null);

  const post = await connection.getBalance(destination);
  const postVault = await connection.getBalance(vaultPda);

  const report = {
    p2_broadcast_signature: sig,
    multisig_pda: multisigPda.toBase58(),
    vault_pda: vaultPda.toBase58(),
    transaction_pda: transactionPda.toBase58(),
    proposal_pda: proposalPda.toBase58(),
    destination: destination.toBase58(),
    pre_destination_lamports: pre,
    post_destination_lamports: post,
    pre_vault_lamports: preVault,
    post_vault_lamports: postVault,
    actual_delta: post - pre,
    expected_delta: 1,
    confirmed_status: status.value?.confirmationStatus,
    finalized: status.value?.confirmationStatus === 'finalized',
    meta_err: txInfo?.meta?.err,
    slot: txInfo?.slot,
    blockTime: txInfo?.blockTime,
    logs: txInfo?.meta?.logMessages,
    unitsConsumed: txInfo?.meta?.computeUnitsConsumed,
  };

  console.log(JSON.stringify(report, null, 2));

  if (report.meta_err || report.actual_delta !== 1) {
    process.exit(1);
  }
}

main().catch(e => { console.error(e); process.exit(1); });
