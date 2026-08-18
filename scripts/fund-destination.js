const fs = require('fs');
const path = require('path');
const { Connection, Keypair, PublicKey, SystemProgram, Transaction } = require('@solana/web3.js');

const MIOS_ROOT = path.resolve(__dirname, '..');
const USERPROFILE = process.env.USERPROFILE || path.resolve(MIOS_ROOT, '..');
const CONFIG_DIR = process.env.MIOS_KEYPAIR_DIR || path.join(USERPROFILE, '.config', 'solana');

const RPC = process.env.SOLANA_RPC_URL || 'https://api.devnet.solana.com';
const DESTINATION_LAMPORTS = 890880;

function loadKeypair(name) {
  const filePath = path.join(CONFIG_DIR, `${name}.json`);
  const secret = JSON.parse(fs.readFileSync(filePath, 'utf8'));
  return Keypair.fromSecretKey(Uint8Array.from(secret));
}

async function sendAndConfirm(connection, tx, signers) {
  tx.sign(...signers);
  const raw = tx.serialize();
  const sig = await connection.sendRawTransaction(raw, { skipPreflight: false, preflightCommitment: 'confirmed' });
  const latest = await connection.getLatestBlockhash('confirmed');
  await connection.confirmTransaction({ signature: sig, blockhash: latest.blockhash, lastValidBlockHeight: latest.lastValidBlockHeight }, 'confirmed');
  return sig;
}

async function main() {
  const connection = new Connection(RPC, 'confirmed');
  const creator = loadKeypair('id');
  const memberB = loadKeypair('id_member_b');

  const pre = await connection.getBalance(memberB.publicKey);
  if (pre >= DESTINATION_LAMPORTS) {
    console.log('Destination already funded, skipping.');
    return;
  }

  const tx = new Transaction();
  tx.add(SystemProgram.transfer({
    fromPubkey: creator.publicKey,
    toPubkey: memberB.publicKey,
    lamports: DESTINATION_LAMPORTS,
  }));

  const latest = await connection.getLatestBlockhash('confirmed');
  tx.recentBlockhash = latest.blockhash;
  tx.feePayer = creator.publicKey;

  const signature = await sendAndConfirm(connection, tx, [creator]);

  const post = await connection.getBalance(memberB.publicKey);

  const report = {
    funding_signature: signature,
    source_address: creator.publicKey.toBase58(),
    destination_address: memberB.publicKey.toBase58(),
    funding_lamports: DESTINATION_LAMPORTS,
    pre_destination_lamports: pre,
    post_destination_lamports: post,
  };

  console.log(JSON.stringify(report, null, 2));
}

main().catch(e => { console.error(e); process.exit(1); });
