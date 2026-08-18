const fs = require('fs');
const path = require('path');
const { Connection, Keypair, PublicKey } = require('@solana/web3.js');
const multisig = require('@sqds/multisig');

const RPC = process.env.SOLANA_RPC_URL || 'https://api.devnet.solana.com';
const PROGRAM_ID = new PublicKey('SQDS4ep65T869zMMBKyuUq6aD6EgTu8psMjkvj52pCf');
const CONFIG_DIR = process.env.MIOS_KEYPAIR_DIR ||
  path.join(process.env.USERPROFILE, '.config', 'solana');

function kp(name) {
  return Keypair.fromSecretKey(
    Uint8Array.from(JSON.parse(
      fs.readFileSync(path.join(CONFIG_DIR, `${name}.json`), 'utf8')
    ))
  );
}

async function main() {
  const connection = new Connection(RPC, 'confirmed');
  const createKey = kp('id_createkey');

  const [multisigPda] = multisig.getMultisigPda({
    createKey: createKey.publicKey,
    programId: PROGRAM_ID,
  });

  const account =
    await multisig.accounts.Multisig.fromAccountAddress(
      connection,
      multisigPda
    );

  const current = Number(account.transactionIndex);

  console.log(JSON.stringify({
    multisig: multisigPda.toBase58(),
    current_transaction_index: current,
    checking: [current, current + 1],
  }, null, 2));

  for (const index of [current, current + 1]) {
    const [txPda] = multisig.getTransactionPda({
      multisigPda,
      index,
      programId: PROGRAM_ID,
    });

    const [proposalPda] = multisig.getProposalPda({
      multisigPda,
      transactionIndex: BigInt(index),
      programId: PROGRAM_ID,
    });

    const [txInfo, proposal] = await Promise.all([
      connection.getAccountInfo(txPda, 'finalized'),
      multisig.accounts.Proposal
        .fromAccountAddress(connection, proposalPda)
        .catch(() => null),
    ]);

    console.log(JSON.stringify({
      index,
      transaction_pda: txPda.toBase58(),
      transaction_exists: !!txInfo,
      proposal_pda: proposalPda.toBase58(),
      proposal_exists: !!proposal,
      proposal_status: proposal?.status?.__kind || 'MISSING',
      approved_count: proposal?.approved?.length || 0,
    }, null, 2));
  }
}

main().catch(e => {
  console.error(e);
  process.exit(1);
});
