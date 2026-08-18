const { PublicKey, TransactionMessage, SystemProgram } = require('@solana/web3.js');
const { getVaultPda, utils } = require('@sqds/multisig');
const crypto = require('crypto');

const PROGRAM_ID = 'SQDS4ep65T869zMMBKyuUq6aD6EgTu8psMjkvj52pCf';

// Aynı anahtarlar Go testinde kullanılacak.
const multisigPda = new PublicKey('CcqFpQSkpSDQytG6dGzPCACuk8H1byKRGEoPyZMdQHsx');
const to = new PublicKey('dev2JBjyB5CshoGsiJCwzdmJYiEUwAXMdqDR7txoFBJ');
const recentBlockhash = '11111111111111111111111111111111';

const [vaultPda] = getVaultPda({ multisigPda, index: 0, programId: new PublicKey(PROGRAM_ID) });

const transferInstruction = SystemProgram.transfer({
  fromPubkey: vaultPda,
  toPubkey: to,
  lamports: 1,
});

const message = new TransactionMessage({
  payerKey: vaultPda,
  recentBlockhash,
  instructions: [transferInstruction],
});

const bytes = utils.transactionMessageToMultisigTransactionMessageBytes({
  message,
  addressLookupTableAccounts: [],
  vaultPda,
});

const base64 = Buffer.from(bytes).toString('base64');
const sha256 = crypto.createHash('sha256').update(Buffer.from(bytes)).digest('hex');

console.log(JSON.stringify({
  base64,
  sha256,
  byteLength: bytes.length,
  accountKeyCount: message.compileToV0Message().staticAccountKeys.length,
  instructionCount: message.compileToV0Message().compiledInstructions.length,
  addressTableLookupCount: 0,
  vaultPda: vaultPda.toBase58(),
  recentBlockhash,
}, null, 2));
