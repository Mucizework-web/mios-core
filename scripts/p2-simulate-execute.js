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
  const transactionIndex = 1n;

  const blockhash = (await connection.getLatestBlockhash('confirmed')).blockhash;

  const executeTx = await multisig.transactions.vaultTransactionExecute({
    connection,
    blockhash,
    feePayer: creator.publicKey,
    multisigPda,
    transactionIndex,
    member: memberB.publicKey,
    programId: PROGRAM_ID,
  });

  executeTx.sign([memberB, creator]);
  const sim = await connection.simulateTransaction(executeTx, { commitment: 'confirmed', replaceRecentBlockhash: false });

  console.log(JSON.stringify({
    multisigPda: multisigPda.toBase58(),
    transactionIndex: Number(transactionIndex),
    execute_simulation: {
      err: sim.value.err,
      logs: sim.value.logs,
      unitsConsumed: sim.value.unitsConsumed,
    },
  }, null, 2));
}

main().catch(e => { console.error(e); process.exit(1); });
