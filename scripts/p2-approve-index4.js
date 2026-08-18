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

async function confirm(connection, signature) {
  const latest = await connection.getLatestBlockhash('confirmed');

  const result = await connection.confirmTransaction({
    signature,
    blockhash: latest.blockhash,
    lastValidBlockHeight: latest.lastValidBlockHeight,
  }, 'confirmed');

  if (result.value.err) {
    throw new Error(
      `confirmation failed: ${JSON.stringify(result.value.err)}`
    );
  }

  return result;
}

async function readProposal(connection, proposalPda) {
  return multisig.accounts.Proposal.fromAccountAddress(
    connection,
    proposalPda
  );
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

  const transactionIndex = 4n;

  const [proposalPda] = multisig.getProposalPda({
    multisigPda,
    transactionIndex,
    programId: PROGRAM_ID,
  });

  let proposal = await readProposal(connection, proposalPda);

  console.log(JSON.stringify({
    stage: 'PRECHECK',
    multisig: multisigPda.toBase58(),
    proposal: proposalPda.toBase58(),
    transaction_index: 2,
    status: proposal.status?.__kind,
    approved_count: proposal.approved?.length ?? 0,
    creator: creator.publicKey.toBase58(),
    member_b: memberB.publicKey.toBase58(),
  }, null, 2));

  if (proposal.status?.__kind !== 'Active') {
    throw new Error(
      `proposal is not Active: ${proposal.status?.__kind}`
    );
  }

  // APPROVE #1 — creator
  if (!proposal.approved?.some(
    x => x.toBase58() === creator.publicKey.toBase58()
  )) {
    const sig1 = await multisig.rpc.proposalApprove({
      connection,
      feePayer: creator,
      member: creator,
      multisigPda,
      transactionIndex,
      programId: PROGRAM_ID,
    });

    await confirm(connection, sig1);

    console.log(JSON.stringify({
      stage: 'APPROVE_1',
      member: creator.publicKey.toBase58(),
      signature: sig1,
    }, null, 2));
  } else {
    console.log(JSON.stringify({
      stage: 'APPROVE_1',
      status: 'ALREADY_APPROVED',
      member: creator.publicKey.toBase58(),
    }, null, 2));
  }

  // Refresh finalized proposal
  for (let i = 0; i < 20; i++) {
    try {
      proposal = await readProposal(connection, proposalPda);
      if ((proposal.approved?.length ?? 0) >= 1) break;
    } catch {}
    await new Promise(r => setTimeout(r, 1000));
  }

  console.log(JSON.stringify({
    stage: 'AFTER_APPROVE_1',
    status: proposal.status?.__kind,
    approved_count: proposal.approved?.length ?? 0,
  }, null, 2));

  // APPROVE #2 — member B
  if (!proposal.approved?.some(
    x => x.toBase58() === memberB.publicKey.toBase58()
  )) {
    const sig2 = await multisig.rpc.proposalApprove({
      connection,
      feePayer: creator,
      member: memberB,
      multisigPda,
      transactionIndex,
      programId: PROGRAM_ID,
    });

    await confirm(connection, sig2);

    console.log(JSON.stringify({
      stage: 'APPROVE_2',
      member: memberB.publicKey.toBase58(),
      fee_payer: creator.publicKey.toBase58(),
      signature: sig2,
    }, null, 2));
  } else {
    console.log(JSON.stringify({
      stage: 'APPROVE_2',
      status: 'ALREADY_APPROVED',
      member: memberB.publicKey.toBase58(),
    }, null, 2));
  }

  for (let i = 0; i < 20; i++) {
    try {
      proposal = await readProposal(connection, proposalPda);
      if ((proposal.approved?.length ?? 0) >= 2) break;
    } catch {}
    await new Promise(r => setTimeout(r, 1000));
  }

  console.log(JSON.stringify({
    stage: 'FINAL',
    proposal: proposalPda.toBase58(),
    status: proposal.status?.__kind,
    approved_count: proposal.approved?.length ?? 0,
    threshold: 2,
  }, null, 2));

  if ((proposal.approved?.length ?? 0) < 2) {
    throw new Error('threshold 2 not reached');
  }

  console.log('\nP2 APPROVALS: PASS');
}

main().catch(e => {
  console.error('\nP2 APPROVALS: FAILED');
  console.error(e);
  process.exit(1);
});
