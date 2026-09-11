#!/usr/bin/env python3
import sys
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from transaction.executor import execute_settlement

if __name__ == "__main__":
    if len(sys.argv) != 4:
        print("Kullanım:")
        print("  python3 run_settlement.py <PRIVATE_KEY_BASE58> <DESTINATION_WALLET> <AMOUNT_SOL>")
        print("")
        print("Örnek:")
        print("  python3 run_settlement.py 5Jxxx...  DestinationWallet111  0.001")
        sys.exit(1)

    private_key = sys.argv[1]
    destination = sys.argv[2]
    amount = float(sys.argv[3])

    print("=" * 50)
    print("MIOS MAINNET SETTLEMENT")
    print("=" * 50)
    execute_settlement(private_key, destination, amount)
