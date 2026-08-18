const fs = require('fs');
const path = require('path');
const { Connection, Keypair, PublicKey } = require('@solana/web3.js');
const multisig = require('@sqds/multisig');

const MIOS_ROOT = path.resolve(__dirname, '..');
const USERPROFILE = process.env.USERPROFILE || path.resolve(MIOS_ROOT, '..');
const CONFIG_DIR = process.env.MIOS_KEYPAIR_DIR || path.join(USERPROFILE, '.config', 'solana');

const RPC = process.env.SOLANA_RPC_URL || 'https://api.devnet.solana.com';
const PROGRAM_ID = new PublicKey(
  'SQDS4ep65T869zMMBKyuUq6aD6EgTu8psMjkvj52pCf'
);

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

  const [multisigPda] = multisig.getMultisigPda({
    createKey: createKey.publicKey,
    programId: PROGRAM_ID,
  });

  const batchIndex = BigInt(4);
  const vaultIndex = 0;

  const [transactionPda] = multisig.getTransactionPda({
    multisigPda,
    index: batchIndex,
    programId: PROGRAM_ID,
  });

  const before = await connection.getAccountInfo(
    transactionPda,
    'finalized'
  );

  console.log(JSON.stringify({
    stage: 'PRECHECK',
    multisig: multisigPda.toBase58(),
    transaction_pda: transactionPda.toBase58(),
    transaction_exists: before !== null,
    batch_index: Number(batchIndex),
    vault_index: vaultIndex,
  }, null, 2));

  if (before !== null) {
    throw new Error('index=2 transaction/batch account already exists');
  }

  const signature = await multisig.rpc.batchCreate({
    connection,
    feePayer: creator,
    multisigPda,
    batchIndex,
    creator,
    rentPayer: creator,
    vaultIndex,
    programId: PROGRAM_ID,
  });

  const status = await connection.confirmTransaction(
    signature,
    'confirmed'
  );

  let after = null;
  for (let i = 0; i < 20; i++) {
    after = await connection.getAccountInfo(transactionPda, 'finalized');
    if (after) break;
    await new Promise(r => setTimeout(r, 1500));
  }

  console.log(JSON.stringify({
    stage: 'BATCH_CREATE',
    signature,
    confirmation_error: status.value.err,
    transaction_pda: transactionPda.toBase58(),
    transaction_exists_finalized: after !== null,
  }, null, 2));

  if (status.value.err) {
    throw new Error(`batchCreate failed: ${JSON.stringify(status.value.err)}`);
  }

  if (!after) {
    throw new Error('batchCreate confirmed but transaction PDA is not finalized');
  }

  console.log('\nP2 INDEX=2 BATCH CREATE: SUCCESS');
}

main().catch((e) => {
  console.error('\nP2 INDEX=2 BATCH CREATE: FAILED');
  console.error(e);
  process.exit(1);
});

