const fs = require('fs');
const path = require('path');
const { Connection, Keypair, PublicKey } = require('@solana/web3.js');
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
  const createKey = loadKeypair('id_createkey');

  const [multisigPda] = multisig.getMultisigPda({
    createKey: createKey.publicKey,
    programId: PROGRAM_ID,
  });

  const transactionIndex = 3n;

  const [proposalPda] = multisig.getProposalPda({
    multisigPda,
    transactionIndex,
    programId: PROGRAM_ID,
  });

  const existing = await connection.getAccountInfo(
    proposalPda,
    'finalized'
  );

  console.log(JSON.stringify({
    stage: 'PRECHECK',
    multisig: multisigPda.toBase58(),
    transaction_index: Number(transactionIndex),
    proposal_pda: proposalPda.toBase58(),
    proposal_exists: existing !== null,
    creator: creator.publicKey.toBase58(),
  }, null, 2));

  if (existing) {
    console.log('Proposal already exists; nothing to create.');
    return;
  }

  const signature = await multisig.rpc.proposalCreate({
    connection,
    feePayer: creator,
    creator,
    multisigPda,
    transactionIndex,
    isDraft: false,
    programId: PROGRAM_ID,
  });

  console.log(JSON.stringify({
    stage: 'PROPOSAL_CREATE',
    signature,
    proposal_pda: proposalPda.toBase58(),
  }, null, 2));

  const latest = await connection.getLatestBlockhash('confirmed');

  const confirmation = await connection.confirmTransaction({
    signature,
    blockhash: latest.blockhash,
    lastValidBlockHeight: latest.lastValidBlockHeight,
  }, 'confirmed');

  console.log(JSON.stringify({
    stage: 'CONFIRM',
    signature,
    confirmation_error: confirmation.value.err,
  }, null, 2));

  for (let i = 0; i < 20; i++) {
    const info = await connection.getAccountInfo(
      proposalPda,
      'finalized'
    );

    if (info) {
      console.log(JSON.stringify({
        stage: 'FINALIZED',
        proposal_pda: proposalPda.toBase58(),
        exists_finalized: true,
      }, null, 2));
      return;
    }

    await new Promise(r => setTimeout(r, 1500));
  }

  throw new Error('Proposal created but not visible at finalized commitment');
}

main().catch(e => {
  console.error('\nP2 PROPOSAL CREATE: FAILED');
  console.error(e);
  process.exit(1);
});
