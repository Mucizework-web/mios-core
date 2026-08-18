const fs = require('fs');
const path = require('path');
const { Connection, Keypair, PublicKey, SystemProgram, Transaction, LAMPORTS_PER_SOL } = require('@solana/web3.js');
const multisig = require('@sqds/multisig');

const MIOS_ROOT = path.resolve(__dirname, '..');
const USERPROFILE = process.env.USERPROFILE || path.resolve(MIOS_ROOT, '..');
const CONFIG_DIR = process.env.MIOS_KEYPAIR_DIR || path.join(USERPROFILE, '.config', 'solana');

const RPC = process.env.SOLANA_RPC_URL || 'https://api.devnet.solana.com';
const PROGRAM_ID = new PublicKey('SQDS4ep65T869zMMBKyuUq6aD6EgTu8psMjkvj52pCf');
const FUNDING_LAMPORTS = 890881;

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
  const createKey = loadKeypair('id_createkey');

  const [multisigPda] = multisig.getMultisigPda({ createKey: createKey.publicKey, programId: PROGRAM_ID });
  const [vaultPda] = multisig.getVaultPda({ multisigPda, index: 0, programId: PROGRAM_ID });

  const preSource = await connection.getBalance(creator.publicKey);
  const preVault = await connection.getBalance(vaultPda);

  if (preVault >= FUNDING_LAMPORTS) {
    console.log('Vault already funded, skipping.');
    return;
  }

  const tx = new Transaction();
  tx.add(SystemProgram.transfer({
    fromPubkey: creator.publicKey,
    toPubkey: vaultPda,
    lamports: FUNDING_LAMPORTS,
  }));

  const latest = await connection.getLatestBlockhash('confirmed');
  tx.recentBlockhash = latest.blockhash;
  tx.feePayer = creator.publicKey;

  const signature = await sendAndConfirm(connection, tx, [creator]);

  const postSource = await connection.getBalance(creator.publicKey);
  const postVault = await connection.getBalance(vaultPda);

  const report = {
    funding_signature: signature,
    source_address: creator.publicKey.toBase58(),
    destination_address: vaultPda.toBase58(),
    funding_lamports: FUNDING_LAMPORTS,
    pre_source_lamports: preSource,
    post_source_lamports: postSource,
    pre_vault_lamports: preVault,
    post_vault_lamports: postVault,
  };

  console.log(JSON.stringify(report, null, 2));
}

main().catch(e => { console.error(e); process.exit(1); });
