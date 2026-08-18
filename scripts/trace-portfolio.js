const sol = require('@solana/web3.js');

async function main() {
  const rpc = process.env.SOLANA_RPC_URL || 'https://api.devnet.solana.com';
  const conn = new sol.Connection(rpc, 'confirmed');
  const a = new sol.PublicKey('EAACX7cN3PUWtsYPiRAMM1itr54v2pdvj3ADni2vJceu');

  console.log('Address:', a.toBase58());
  console.log('RPC:', rpc);

  const bal = await conn.getBalance(a);
  console.log('Native balance (lamports):', bal);
  console.log('Native balance (SOL):', bal / 1e9);

  const tokens = await conn.getParsedTokenAccountsByOwner(a, { programId: sol.TOKEN_PROGRAM_ID });
  console.log('Token accounts:', tokens.value.length);

  for (const v of tokens.value) {
    const info = v.account.data.parsed.info;
    console.log('Token mint:', info.mint, 'uiAmount:', info.tokenAmount.uiAmount);
  }
}

main().catch(e => { console.error(e); process.exit(1); });
