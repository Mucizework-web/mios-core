const fs = require('fs');
const path = require('path');
const { Connection, Keypair, LAMPORTS_PER_SOL } = require('@solana/web3.js');

const CONFIG_DIR = path.join(process.env.USERPROFILE, '.config', 'solana');
const RPC = process.env.SOLANA_RPC_URL || 'https://api.devnet.solana.com';

function ensureKeypair(name) {
  const filePath = path.join(CONFIG_DIR, `${name}.json`);
  if (fs.existsSync(filePath)) {
    const secret = JSON.parse(fs.readFileSync(filePath, 'utf8'));
    return Keypair.fromSecretKey(Uint8Array.from(secret));
  }
  const kp = Keypair.generate();
  fs.mkdirSync(CONFIG_DIR, { recursive: true });
  fs.writeFileSync(filePath, JSON.stringify(Array.from(kp.secretKey)));
  return kp;
}

async function main() {
  const connection = new Connection(RPC, 'confirmed');

  const createKey = ensureKeypair('id_createkey');
  const memberB = ensureKeypair('id_member_b');

  const createBalance = await connection.getBalance(createKey.publicKey).catch(() => 0);
  const memberBBalance = await connection.getBalance(memberB.publicKey).catch(() => 0);

  console.log(JSON.stringify({
    create_key_public: createKey.publicKey.toBase58(),
    create_key_file: path.join(CONFIG_DIR, 'id_createkey.json'),
    create_key_balance_lamports: createBalance,
    member_b_public: memberB.publicKey.toBase58(),
    member_b_file: path.join(CONFIG_DIR, 'id_member_b.json'),
    member_b_balance_lamports: memberBBalance,
    airdrop_status: 'FAILED_OR_DISABLED',
  }, null, 2));
}

main().catch(e => { console.error(e); process.exit(1); });
