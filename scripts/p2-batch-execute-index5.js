const fs = require('fs');
const path = require('path');
const {
  Connection,
  Keypair,
  PublicKey,
} = require('@solana/web3.js');

const multisig = require('@sqds/multisig');

const MIOS_ROOT = path.resolve(__dirname, '..');
const USERPROFILE =
  process.env.USERPROFILE || path.resolve(MIOS_ROOT, '..');

const CONFIG_DIR =
  process.env.MIOS_KEYPAIR_DIR ||
  path.join(USERPROFILE, '.config', 'solana');

const RPC =
  process.env.SOLANA_RPC_URL ||
  'https://api.devnet.solana.com';

const PROGRAM_ID = new PublicKey(
  'SQDS4ep65T869zMMBKyuUq6aD6EgTu8psMjkvj52pCf'
);

const BATCH_INDEX = 5n;
const TRANSACTION_INDEX = 1;

const DESTINATION = new PublicKey(
  '65q8TcKpTMjzNAyFF8RckHEHsqvPTMgKqmDAqHCdHZSj'
);

function loadKeypair(name) {
  const filePath = path.join(CONFIG_DIR, `${name}.json`);
  const secret = JSON.parse(fs.readFileSync(filePath, 'utf8'));
  return Keypair.fromSecretKey(Uint8Array.from(secret));
}

async function waitFinalizedAccount(connection, pubkey, attempts = 30) {
  for (let i = 0; i < attempts; i++) {
    const account = await connection.getAccountInfo(
      pubkey,
      'finalized'
    );

    if (account) return account;

    await new Promise((r) => setTimeout(r, 1000));
  }

  return null;
}

async function main() {
  const connection = new Connection(RPC, 'confirmed');

  const creator = loadKeypair('id');
  const memberB = loadKeypair('id_member_b');
  const createKey = loadKeypair('id_createkey');

  const [multisigPda] =
    multisig.getMultisigPda({
      createKey: createKey.publicKey,
      programId: PROGRAM_ID,
    });

  const [batchPda] =
    multisig.getTransactionPda({
      multisigPda,
      index: BATCH_INDEX,
      programId: PROGRAM_ID,
    });

  const [batchTransactionPda] =
    multisig.getBatchTransactionPda({
      multisigPda,
      batchIndex: BATCH_INDEX,
      transactionIndex: TRANSACTION_INDEX,
      programId: PROGRAM_ID,
    });

  const [proposalPda] =
    multisig.getProposalPda({
      multisigPda,
      transactionIndex: BATCH_INDEX,
      programId: PROGRAM_ID,
    });

  const proposal =
    await multisig.accounts.Proposal.fromAccountAddress(
      connection,
      proposalPda
    );

  const batch =
    await multisig.accounts.Batch.fromAccountAddress(
      connection,
      batchPda
    );

  const batchTransaction =
    await multisig.accounts.VaultBatchTransaction.fromAccountAddress(
      connection,
      batchTransactionPda
    );

  console.log(JSON.stringify({
    stage: 'PRECHECK',
    multisig: multisigPda.toBase58(),
    proposal: proposalPda.toBase58(),
    proposal_status: proposal.status?.__kind,
    approved_count: proposal.approved?.length ?? 0,
    threshold: 2,
    batch: batchPda.toBase58(),
    batch_transaction: batchTransactionPda.toBase58(),
    batch_index: Number(BATCH_INDEX),
    transaction_index: TRANSACTION_INDEX,
    vault_index: batch.vaultIndex,
    destination: DESTINATION.toBase58(),
  }, null, 2));

  if (proposal.status?.__kind !== 'Approved') {
    throw new Error(
      `Proposal must be Approved before execute: ${proposal.status?.__kind}`
    );
  }

  if ((proposal.approved?.length ?? 0) < 2) {
    throw new Error(
      `Approval threshold not reached: ${proposal.approved?.length ?? 0}/2`
    );
  }

  if (!batchTransaction) {
    throw new Error('BatchTransaction account missing');
  }

  const destinationBefore =
    await connection.getBalance(
      DESTINATION,
      'finalized'
    );

  const blockhash =
    await connection.getLatestBlockhash('confirmed');

  const executeTx =
    await multisig.transactions.batchExecuteTransaction({
      connection,
      blockhash: blockhash.blockhash,
      feePayer: creator.publicKey,
      multisigPda,
      member: memberB.publicKey,
      batchIndex: BATCH_INDEX,
      transactionIndex: TRANSACTION_INDEX,
      programId: PROGRAM_ID,
    });

  executeTx.sign([
    creator,
    memberB,
  ]);

  console.log(JSON.stringify({
    stage: 'ACCOUNT_DIAGNOSTICS',
    static_account_keys: executeTx.message.staticAccountKeys.map(
      (k, i) => ({ index: i, address: k.toBase58() })
    ),
  }, null, 2));

  for (let i = 0; i < executeTx.message.staticAccountKeys.length; i++) {
    const key = executeTx.message.staticAccountKeys[i];
    const info = await connection.getAccountInfo(key, 'finalized');

    console.log(JSON.stringify({
      account_index: i,
      address: key.toBase58(),
      exists: !!info,
      lamports: info?.lamports ?? 0,
      owner: info?.owner?.toBase58() ?? null,
      executable: info?.executable ?? false,
      data_len: info?.data?.length ?? 0,
    }, null, 2));
  }

  const simulation =
    await connection.simulateTransaction(
      executeTx,
      {
        commitment: 'confirmed',
        replaceRecentBlockhash: false,
      }
    );

  console.log(JSON.stringify({
    stage: 'SIMULATION',
    err: simulation.value.err,
    unitsConsumed: simulation.value.unitsConsumed,
    logs: simulation.value.logs,
  }, null, 2));

  if (simulation.value.err) {
    throw new Error(
      `Batch execute simulation failed: ${JSON.stringify(
        simulation.value.err
      )}`
    );
  }

  const signature =
    await connection.sendTransaction(executeTx);

  console.log(JSON.stringify({
    stage: 'BROADCAST',
    signature,
  }, null, 2));

  const confirmation =
    await connection.confirmTransaction({
      signature,
      blockhash: blockhash.blockhash,
      lastValidBlockHeight:
        blockhash.lastValidBlockHeight,
    }, 'finalized');

  console.log(JSON.stringify({
    stage: 'FINALIZED_CONFIRM',
    signature,
    confirmation_error: confirmation.value.err,
  }, null, 2));

  if (confirmation.value.err) {
    throw new Error(
      `Finalized confirmation returned error: ${JSON.stringify(
        confirmation.value.err
      )}`
    );
  }

  const txInfo =
    await connection.getTransaction(
      signature,
      {
        commitment: 'finalized',
        maxSupportedTransactionVersion: 0,
      }
    );

  if (!txInfo) {
    throw new Error(
      'Finalized signature exists but transaction data is unavailable'
    );
  }

  if (txInfo.meta?.err) {
    throw new Error(
      `Finalized transaction meta.err != null: ${JSON.stringify(
        txInfo.meta.err
      )}`
    );
  }

  const destinationAfter =
    await connection.getBalance(
      DESTINATION,
      'finalized'
    );

  console.log(JSON.stringify({
    stage: 'SETTLEMENT_VERIFY',
    signature,
    meta_err: txInfo.meta?.err ?? null,
    destination: DESTINATION.toBase58(),
    destination_before: destinationBefore,
    destination_after: destinationAfter,
    destination_delta:
      destinationAfter - destinationBefore,
  }, null, 2));

  console.log(JSON.stringify({
    P2_BATCH_EXECUTION: 'PASS',
    signature,
    finalized: true,
    meta_err: null,
    destination_delta:
      destinationAfter - destinationBefore,
  }, null, 2));
}

main().catch((e) => {
  console.error('\nP2 BATCH EXECUTE: FAILED');
  console.error(e);
  process.exit(1);
});

