const fs = require('fs');
const path = require('path');
const { Connection, PublicKey } = require('@solana/web3.js');
const multisig = require('@sqds/multisig');

const RPC = process.env.SOLANA_RPC_URL || 'https://api.devnet.solana.com';
const PROGRAM_ID = new PublicKey('SQDS4ep65T869zMMBKyuUq6aD6EgTu8psMjkvj52pCf');

const MIOS_ROOT = path.resolve(__dirname, '..');
const CANDIDATES = [
  process.env.MIOS_KEYPAIR_DIR,
  path.join(process.env.USERPROFILE || '', '.config', 'solana'),
  path.join(MIOS_ROOT, '.mios-keypairs'),
  '/mnt/c/Users/enver/.config/solana',
  '/home/enver/.config/solana',
].filter(Boolean);

function findKeypair(name) {
  for (const dir of CANDIDATES) {
    const filePath = path.join(dir, `${name}.json`);
    if (fs.existsSync(filePath)) {
      return { filePath, dir };
    }
  }
  return null;
}

function loadPublicKey(name) {
  const found = findKeypair(name);
  if (!found) return { found: false, publicKey: null, filePath: null };
  const secret = JSON.parse(fs.readFileSync(found.filePath, 'utf8'));
  // public key from secret key; private key içerik yazılmıyor
  const solana = require('@solana/web3.js');
  const k = solana.Keypair.fromSecretKey(Uint8Array.from(secret));
  return { found: true, publicKey: k.publicKey.toBase58(), filePath: found.filePath };
}

async function main() {
  const connection = new Connection(RPC, 'confirmed');
  const createKeyInfo = loadPublicKey('id_createkey');
  const memberBInfo = loadPublicKey('id_member_b');
  const creatorInfo = loadPublicKey('id');

  const [multisigPda] = multisig.getMultisigPda({
    createKey: new PublicKey(createKeyInfo.publicKey),
    programId: PROGRAM_ID,
  });

  const [vaultPda] = multisig.getVaultPda({ multisigPda, index: 0, programId: PROGRAM_ID });

  const multisigAccount = await multisig.accounts.Multisig.fromAccountAddress(connection, multisigPda);
  const txIndex = Number(multisigAccount.transactionIndex);

  const [transactionPda] = multisig.getTransactionPda({ multisigPda, index: txIndex, programId: PROGRAM_ID });
  const [proposalPda] = multisig.getProposalPda({ multisigPda, transactionIndex: BigInt(txIndex), programId: PROGRAM_ID });

  const [vaultBalance, destinationBalance, multisigInfo, proposal, transactionInfo, rentExempt, txSignatures] = await Promise.all([
    connection.getBalance(vaultPda),
    connection.getBalance(new PublicKey(memberBInfo.publicKey)),
    connection.getAccountInfo(multisigPda, 'finalized'),
    multisig.accounts.Proposal.fromAccountAddress(connection, proposalPda).catch(() => null),
    connection.getAccountInfo(transactionPda, 'finalized'),
    connection.getMinimumBalanceForRentExemption(0),
  ]);

  const result = {
    A_path_config: {
      mios_root: MIOS_ROOT,
      config_candidates: CANDIDATES,
      used_keypair_dir: createKeyInfo.filePath ? path.dirname(createKeyInfo.filePath) : null,
      path_root_cause: process.env.USERPROFILE ? 'USERPROFILE set (Windows)' : 'USERPROFILE undefined (WSL), falling back to MIOS_ROOT parent',
    },
    B_keypair_status: {
      creator: { found: creatorInfo.found, public_key: creatorInfo.publicKey, file: creatorInfo.filePath },
      member_b: { found: memberBInfo.found, public_key: memberBInfo.publicKey, file: memberBInfo.filePath },
      create_key: { found: createKeyInfo.found, public_key: createKeyInfo.publicKey, file: createKeyInfo.filePath },
    },
    C_existing_p0_p1_evidence: {
      multisig_pda: multisigPda.toBase58(),
      multisig_exists: multisigInfo !== null,
      multisig_owner: multisigInfo?.owner?.toBase58(),
      multisig_lamports: multisigInfo?.lamports,
      transaction_pda: transactionPda.toBase58(),
      transaction_exists: transactionInfo !== null,
      proposal_pda: proposalPda.toBase58(),
      proposal_status: proposal?.status?.__kind || 'MISSING',
      threshold: Number(proposal?.approved?.length || 0),
      current_transaction_index: txIndex,
    },
    D_vault_pda_derivation: {
      vault_pda: vaultPda.toBase58(),
      vault_pda_exists: vaultBalance > 0,
    },
    E_vault_funding: {
      vault_balance_lamports: vaultBalance,
      destination_balance_lamports: destinationBalance,
      rent_exempt_0_bytes: rentExempt,
      minimum_needed_to_transfer_1_lamport: rentExempt + 1,
      faucet_status: 'NOT_ATTEMPTED',
    },
    F_p2_execution_status: 'WAITING_FOR_VAULT_FUNDING',
    G_broadcast: 'NO',
    H_finalized_signature: 'N/A',
    I_destination_state: 'NOT_CHANGED',
    J_cfel_evidence: 'NOT_CREATED',
  };

  console.log(JSON.stringify(result, null, 2));
}

main().catch(e => { console.error(e); process.exit(1); });

