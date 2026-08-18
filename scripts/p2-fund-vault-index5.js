const fs = require('fs');
const path = require('path');
const {
  Connection,
  Keypair,
  PublicKey,
  SystemProgram,
  Transaction,
} = require('@solana/web3.js');

const RPC =
  process.env.SOLANA_RPC_URL ||
  'https://api.devnet.solana.com';

const CONFIG_DIR =
  process.env.MIOS_KEYPAIR_DIR ||
  path.join(
    process.env.USERPROFILE,
    '.config',
    'solana'
  );

const VAULT = new PublicKey(
  'HDdDg5UCfgTSc7JzqwkPc48bxTrrZvEhCZuhSsB3FECe'
);

function loadKeypair(name) {
  const secret = JSON.parse(
    fs.readFileSync(
      path.join(CONFIG_DIR, `${name}.json`),
      'utf8'
    )
  );

  return Keypair.fromSecretKey(
    Uint8Array.from(secret)
  );
}

async function main() {
  const connection = new Connection(RPC, 'confirmed');
  const creator = loadKeypair('id');

  const before = await connection.getBalance(
    VAULT,
    'finalized'
  );

  const rentMinimum =
    await connection.getMinimumBalanceForRentExemption(0);

  console.log(JSON.stringify({
    stage: 'PRECHECK',
    vault: VAULT.toBase58(),
    before,
    rent_minimum: rentMinimum,
    required_after: rentMinimum + 1,
  }, null, 2));

  const requiredTopUp =
    Math.max(1, rentMinimum + 1 - before);

  const tx = new Transaction().add(
    SystemProgram.transfer({
      fromPubkey: creator.publicKey,
      toPubkey: VAULT,
      lamports: requiredTopUp,
    })
  );

  const signature =
    await connection.sendTransaction(
      tx,
      [creator]
    );

  const latest =
    await connection.getLatestBlockhash(
      'confirmed'
    );

  await connection.confirmTransaction({
    signature,
    blockhash: latest.blockhash,
    lastValidBlockHeight:
      latest.lastValidBlockHeight,
  }, 'confirmed');

  const after =
    await connection.getBalance(
      VAULT,
      'finalized'
    );

  console.log(JSON.stringify({
    stage: 'FUNDED',
    signature,
    top_up_lamports: requiredTopUp,
    before,
    after,
    rent_minimum: rentMinimum,
    rent_safe: after >= rentMinimum + 1,
  }, null, 2));

  if (after < rentMinimum + 1) {
    throw new Error(
      `Vault funding insufficient: ${after} < ${rentMinimum + 1}`
    );
  }
}

main().catch(e => {
  console.error('\nP2 VAULT FUNDING: FAILED');
  console.error(e);
  process.exit(1);
});
