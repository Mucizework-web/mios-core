#!/usr/bin/env python3
# -*- coding: utf-8 -*-

"""
================================================================================
  MIOS CORE — MZC DASHBOARD & TELEGRAM COMMAND PROVIDER
  Module       : mzc_panel_provider.py
  Integrates   : Central Token Registry + Treasury + Bot Fleet + CFEL Seals
================================================================================
"""

import json
import os
import sys
from datetime import datetime, timezone
from typing import Any, Dict, List

sys.path.append("/home/yunuskalkan/01_MIOS_CORE/runtime")
from mzc_payment_service import MZCPaymentService, MZCTokenRegistry

class MZCPanelProvider:
    """MIOS Web Panel ve Telegram botlari icin merkezi MZC veri saglayicisi."""

    def __init__(self):
        self.service = MZCPaymentService()
        self.registry = MZCTokenRegistry.get_registry()

    def get_dashboard_payload(self) -> Dict[str, Any]:
        status = self.service.get_treasury_status()
        self.service._load_treasury()
        bot_reg = self.service.treasury_data.get("BOT_REGISTRY", {})

        bot_list = []
        for b_id, b_data in bot_reg.items():
            bot_list.append({
                "bot_id": b_id,
                "name": b_data.get("name", b_id),
                "wallet": b_data.get("wallet", "0x0"),
                "allocated_mzc": b_data.get("allocated_mzc", 0.0),
                "daily_limit_mzc": b_data.get("daily_spending_limit", 0.0),
                "daily_used_mzc": b_data.get("daily_used_mzc", 0.0),
                "status": "ACTIVE" if b_data.get("allocated_mzc", 0) > 0 else "LOW_BALANCE"
            })

        cfel_events = self.service.cfel.events()
        recent_transfers = []
        for ev in reversed(cfel_events[-10:]):
            p = ev.get("payload", {})
            recent_transfers.append({
                "id": ev.get("id"),
                "timestamp": ev.get("timestamp"),
                "type": ev.get("type"),
                "from": p.get("from"),
                "to": p.get("to"),
                "amount": p.get("amount"),
                "tx_hash": p.get("tx_hash"),
                "cfel_hash": ev.get("hash"),
                "status": p.get("status", "CONFIRMED")
            })

        return {
            "token_info": {
                "name": self.registry.get("NAME", "Mucize Coin"),
                "symbol": self.registry.get("SYMBOL", "MZC"),
                "contract": self.registry.get("CONTRACT", "0xf06A8832d048a6d500CDDb2aE4100C3Bc79e34AC"),
                "network": self.registry.get("NETWORK", "Polygon"),
                "chain_id": self.registry.get("CHAIN_ID", 137),
                "decimals": self.registry.get("DECIMALS", 18),
                "total_supply": self.registry.get("TOTAL_SUPPLY_ONCHAIN", 1000000000.0),
                "status": self.registry.get("STATUS", "INTERNAL_ECOSYSTEM"),
                "role": self.registry.get("ROLE", "MucizeWork Ecosystem Currency"),
                "policy": self.registry.get("SINGLE_CURRENCY_POLICY", "ONE ECOSYSTEM, ONE CORE, ONE CURRENCY, ONE MZC")
            },
            "treasury_overview": {
                "master_address": status.get("master_address"),
                "operations_address": status.get("operations_address"),
                "total_bot_allocations": status.get("total_bot_allocations_mzc"),
                "active_bots": status.get("registered_bots_count"),
                "polygon_gas_gwei": status.get("gas_price_gwei"),
                "cfel_sealed_events_count": len(cfel_events)
            },
            "bot_allocations": bot_list,
            "recent_cfel_transfers": recent_transfers
        }

    def handle_telegram_command(self, cmd: str, args: List[str] = None) -> str:
        """Telegram bot komutlarini yetkili formatta yanitlar."""
        cmd = cmd.lower().strip()
        data = self.get_dashboard_payload()
        t = data["token_info"]
        tr = data["treasury_overview"]

        if cmd in ("/mzc", "/mzcinfo"):
            return (
                f"💎 *[MIOS CORE — MZC TOKEN REGISTRY]*\n\n"
                f"• *Token:* `{t['name']} ({t['symbol']})`\n"
                f"• *Kontrat:* `{t['contract']}`\n"
                f"• *Ağ:* `{t['network']} (Chain ID {t['chain_id']})`\n"
                f"• *Ondalık:* `{t['decimals']}`\n"
                f"• *Toplam Arz:* `{t['total_supply']:,.0f} MZC`\n"
                f"• *Ekosistem Rolü:* `{t['role']}`\n"
                f"• *Durum:* `{t['status']}`\n"
                f"• *İlke:* `{t['policy']}`"
            )
        elif cmd in ("/mzcbalance", "/mzctreasury"):
            return (
                f"🏦 *[MZC TREASURY & BOT ALLOCATIONS]*\n\n"
                f"• *Master Kasa:* `{tr['master_address']}`\n"
                f"• *Operasyon Kasa:* `{tr['operations_address']}`\n"
                f"• *Botlara Tahsis Edilen:* `{tr['total_bot_allocations']:.2f} MZC`\n"
                f"• *Aktif Bot Sayısı:* `{tr['active_bots']}`\n"
                f"• *Polygon Gas:* `{tr['polygon_gas_gwei']:.1f} Gwei`\n"
                f"• *Mühürlü CFEL Kaydı:* `{tr['cfel_sealed_events_count']}`"
            )
        elif cmd in ("/mzctransfers", "/mzclog"):
            recent = data.get("recent_cfel_transfers", [])
            if not recent:
                return "ℹ️ Henüz MZC mutabakat kaydı bulunmuyor."
            lines = ["📜 *[SON MZC MUTABAKATLARI (CFEL MÜHÜRLÜ)]*\n"]
            for r in recent[:5]:
                tx = r['tx_hash'][:8] + '...' if r['tx_hash'] else 'N/A'
                lines.append(f"• `#{r['id']}` *{r['amount']} MZC* ({r['from']} ➔ {r['to']})\n  TX: `{tx}` | `{r['status']}`")
            return "\n".join(lines)
        return "❓ Bilinmeyen komut. Kullanım: /mzc, /mzcbalance, /mzctransfers"

if __name__ == "__main__":
    provider = MZCPanelProvider()
    print("=== MZC PANEL DASHBOARD DATA ===")
    print(json.dumps(provider.get_dashboard_payload(), indent=2))
    print("\n=== TELEGRAM COMMAND TEST (/mzc) ===")
    print(provider.handle_telegram_command("/mzc"))
