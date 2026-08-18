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

  const transactionIndex = 5n;

  const [proposalPda] = multisig.getProposalPda({
    multisigPda,
    transactionIndex,
    programId: PROGRAM_ID,
  });

  const proposal =
    await multisig.accounts.Proposal.fromAccountAddress(
      connection,
      proposalPda
    );

  console.log(JSON.stringify({
    stage: 'PRECHECK',
    multisig: multisigPda.toBase58(),
    proposal: proposalPda.toBase58(),
    transaction_index: Number(transactionIndex),
    status: proposal.status.__kind,
  }, null, 2));

  if (proposal.status.__kind !== 'Draft') {
    throw new Error(
      `Expected Draft, got ${proposal.status.__kind}`
    );
  }

  const signature =
    await multisig.rpc.proposalActivate({
      connection,
      feePayer: creator,
      member: creator,
      multisigPda,
      transactionIndex,
      programId: PROGRAM_ID,
    });

  console.log(JSON.stringify({
    stage: 'ACTIVATE',
    signature,
  }, null, 2));

  const latest =
    await connection.getLatestBlockhash('confirmed');

  await connection.confirmTransaction({
    signature,
    blockhash: latest.blockhash,
    lastValidBlockHeight: latest.lastValidBlockHeight,
  }, 'confirmed');

  let after = null;

  for (let i = 0; i < 20; i++) {
    after =
      await multisig.accounts.Proposal
        .fromAccountAddress(connection, proposalPda)
        .catch(() => null);

    if (after && after.status.__kind === 'Active') break;

    await new Promise(r => setTimeout(r, 1000));
  }

  console.log(JSON.stringify({
    stage: 'FINAL',
    proposal: proposalPda.toBase58(),
    status: after?.status?.__kind || 'MISSING',
  }, null, 2));

  if (!after || after.status.__kind !== 'Active') {
    throw new Error('Proposal did not reach Active');
  }
}

main().catch(e => {
  console.error('\nP2 PROPOSAL ACTIVATE: FAILED');
  console.error(e);
  process.exit(1);
});
