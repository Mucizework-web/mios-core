const fs = require('fs');
const path = require('path');
const {
  Connection,
  Keypair,
  PublicKey,
  SystemProgram,
  TransactionMessage,
} = require('@solana/web3.js');

const multisig = require('@sqds/multisig');

const CONFIG_DIR =
  process.env.MIOS_KEYPAIR_DIR ||
  path.join(process.env.USERPROFILE, '.config', 'solana');

const RPC =
  process.env.SOLANA_RPC_URL ||
  'https://api.devnet.solana.com';

const PROGRAM_ID = new PublicKey(
  'SQDS4ep65T869zMMBKyuUq6aD6EgTu8psMjkvj52pCf'
);

function loadKeypair(name) {
  const file = path.join(CONFIG_DIR, `${name}.json`);
  return Keypair.fromSecretKey(
    Uint8Array.from(JSON.parse(fs.readFileSync(file, 'utf8')))
  );
}

async function main() {
  const connection = new Connection(RPC, 'confirmed');

  const creator = loadKeypair('id');
  const memberB = loadKeypair('id_member_b');
  const createKey = loadKeypair('id_createkey');

  const [multisigPda] = multisig.getMultisigPda({
    createKey: createKey.publicKey,
    programId: PROGRAM_ID,
  });

  const [vaultPda] = multisig.getVaultPda({
    multisigPda,
    index: 0,
    programId: PROGRAM_ID,
  });

  const batchIndex = 3n;
  const transactionIndex = 1;

  const [batchPda] = multisig.getTransactionPda({
    multisigPda,
    index: batchIndex,
    programId: PROGRAM_ID,
  });

  const [proposalPda] = multisig.getProposalPda({
    multisigPda,
    transactionIndex: batchIndex,
    programId: PROGRAM_ID,
  });

  const [batchTransactionPda] =
    multisig.getBatchTransactionPda({
      multisigPda,
      batchIndex,
      transactionIndex,
      programId: PROGRAM_ID,
    });

  const destination = memberB.publicKey;

  const vaultBalance = await connection.getBalance(
    vaultPda,
    'finalized'
  );

  const proposal =
    await multisig.accounts.Proposal.fromAccountAddress(
      connection,
      proposalPda
    );

  console.log(JSON.stringify({
    stage: 'PRECHECK',
    multisig: multisigPda.toBase58(),
    vault: vaultPda.toBase58(),
    batch: batchPda.toBase58(),
    batch_transaction: batchTransactionPda.toBase58(),
    proposal: proposalPda.toBase58(),
    proposal_status: proposal.status?.__kind,
    approved_count: proposal.approved?.length ?? 0,
    batch_index: Number(batchIndex),
    transaction_index: transactionIndex,
    vault_balance_lamports: vaultBalance,
    destination: destination.toBase58(),
  }, null, 2));

  if (proposal.status?.__kind !== 'Approved') {
    throw new Error(
      `proposal is not Approved: ${proposal.status?.__kind}`
    );
  }

  if ((proposal.approved?.length ?? 0) < 2) {
    throw new Error('approval threshold 2 not reached');
  }

  const existing =
    await connection.getAccountInfo(
      batchTransactionPda,
      'finalized'
    );

  if (existing) {
    console.log(JSON.stringify({
      stage: 'ALREADY_EXISTS',
      batch_transaction: batchTransactionPda.toBase58(),
    }, null, 2));
    return;
  }

  if (vaultBalance < 1) {
    throw new Error('vault has insufficient balance for 1 lamport transfer');
  }

  /*
   * The transaction executed by the Squads vault.
   * IMPORTANT: payerKey is the vault PDA because the vault
   * is the authority/source of the eventual SOL transfer.
   */
  const { blockhash } =
    await connection.getLatestBlockhash('confirmed');

  const transferInstruction =
    SystemProgram.transfer({
      fromPubkey: vaultPda,
      toPubkey: destination,
      lamports: 1,
    });

  const transactionMessage =
    new TransactionMessage({
      payerKey: vaultPda,
      recentBlockhash: blockhash,
      instructions: [transferInstruction],
    });

  const signature =
    await multisig.rpc.batchAddTransaction({
      connection,
      feePayer: creator,
      multisigPda,
      member: creator,
      vaultIndex: 0,
      batchIndex,
      transactionIndex,
      ephemeralSigners: 0,
      transactionMessage,
      programId: PROGRAM_ID,
    });

  console.log(JSON.stringify({
    stage: 'BATCH_ADD_TRANSACTION',
    signature,
    batch: batchPda.toBase58(),
    batch_transaction: batchTransactionPda.toBase58(),
    destination: destination.toBase58(),
    lamports: 1,
  }, null, 2));

  const latest =
    await connection.getLatestBlockhash('confirmed');

  const confirmation =
    await connection.confirmTransaction({
      signature,
      blockhash: latest.blockhash,
      lastValidBlockHeight: latest.lastValidBlockHeight,
    }, 'confirmed');

  if (confirmation.value.err) {
    throw new Error(
      `batchAdd confirmation failed: ${JSON.stringify(
        confirmation.value.err
      )}`
    );
  }

  console.log(JSON.stringify({
    stage: 'CONFIRMED',
    signature,
    confirmation_error: confirmation.value.err,
  }, null, 2));

  for (let i = 0; i < 20; i++) {
    const info =
      await connection.getAccountInfo(
        batchTransactionPda,
        'finalized'
      );

    if (info) {
      console.log(JSON.stringify({
        stage: 'FINALIZED',
        batch_transaction: batchTransactionPda.toBase58(),
        exists_finalized: true,
      }, null, 2));
      return;
    }

    await new Promise(r => setTimeout(r, 1000));
  }

  throw new Error(
    'batchAdd confirmed but batch transaction is not finalized'
  );
}

main().catch(e => {
  console.error('\nP2 BATCH ADD: FAILED');
  console.error(e);
  process.exit(1);
});
