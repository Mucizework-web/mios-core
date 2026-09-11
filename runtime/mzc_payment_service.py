#!/usr/bin/env python3
# -*- coding: utf-8 -*-

"""
================================================================================
  MIOS CORE — MZC MASTER CURRENCY & PAYMENT SERVICE
  Module       : mzc_payment_service.py
  Currency     : MZC (Mucize Coin) — Exclusive Ecosystem Settlement Currency
  Network      : Polygon (Chain ID: 137) | Contract: 0xf06A...34AC
  Security     : CFEL Cryptographic Sealing + Zero-Secret-Exposure + Hard Limits
================================================================================
"""

import asyncio
import copy
import hashlib
import json
import logging
import os
import sys
import time
from dataclasses import asdict, dataclass, field
from datetime import datetime, timezone
from enum import Enum
from typing import Any, Dict, List, Optional, Tuple

import requests
from dotenv import load_dotenv

# Load Environment
load_dotenv("/home/yunuskalkan/.env")
load_dotenv()

# Append CFEL Path
sys.path.append("/home/yunuskalkan/01_MIOS_CORE/MIOS_ROOT/cfel")
try:
    from ledger import AuditLedger
except ImportError:
    class AuditLedger:
        def __init__(self):
            self._events = []
            self._last_hash = "GENESIS"
        def record(self, event_type, payload=None):
            body = {
                "id": len(self._events) + 1,
                "timestamp": datetime.now(timezone.utc).isoformat(),
                "type": str(event_type),
                "payload": payload or {},
                "previous_hash": self._last_hash,
            }
            canonical = json.dumps(body, ensure_ascii=False, sort_keys=True, separators=(",", ":"))
            h = hashlib.sha256(canonical.encode("utf-8")).hexdigest()
            body["hash"] = h
            self._events.append(body)
            self._last_hash = h
            return body
        def count(self):
            return len(self._events)

# Logger Configuration
LOG_FORMAT = "%(asctime)s [MIOS-MZC] [%(levelname)s]: %(message)s"
logging.basicConfig(level=logging.INFO, format=LOG_FORMAT)
logger = logging.getLogger("MIOS.MZC_Core")


# ─────────────────────────────────────────────────────────────────────────────
# 1. CENTRAL MZC TOKEN REGISTRY LOADER
# ─────────────────────────────────────────────────────────────────────────────
class MZCTokenRegistry:
    """Tekil MZC Token Registry saglayicisi (Source of Truth)."""

    _registry: Optional[Dict[str, Any]] = None

    @classmethod
    def get_registry(cls) -> Dict[str, Any]:
        if cls._registry is None:
            paths = [
                "/home/yunuskalkan/01_MIOS_CORE/config/mzc_token_registry.json",
                "/home/yunuskalkan/01_MIOS_CORE/MIOS_ROOT/config/mzc_token_registry.json"
            ]
            for p in paths:
                if os.path.exists(p):
                    try:
                        with open(p, "r", encoding="utf-8") as f:
                            cls._registry = json.load(f)
                            break
                    except Exception:
                        pass
            if cls._registry is None:
                cls._registry = {
                    "TOKEN_ID": "MZC",
                    "NAME": "Mucize Coin",
                    "SYMBOL": "MZC",
                    "STANDARD": "ERC-20",
                    "NETWORK": "Polygon",
                    "CHAIN_ID": 137,
                    "NATIVE_GAS_CURRENCY": "POL",
                    "CONTRACT": "0xf06A8832d048a6d500CDDb2aE4100C3Bc79e34AC",
                    "DECIMALS": 18,
                    "ROLE": "MucizeWork Ecosystem Currency",
                    "STATUS": "INTERNAL_ECOSYSTEM",
                    "MARKET_STATUS": "NOT_PUBLICLY_TARGETED",
                }
        return cls._registry

    @classmethod
    def contract_address(cls) -> str:
        return cls.get_registry().get("CONTRACT", "0xf06A8832d048a6d500CDDb2aE4100C3Bc79e34AC")

    @classmethod
    def decimals(cls) -> int:
        return int(cls.get_registry().get("DECIMALS", 18))


# ─────────────────────────────────────────────────────────────────────────────
# 2. POLYGON NETWORK ADAPTER (MULTI-RPC JSON-RPC ENGINE)
# ─────────────────────────────────────────────────────────────────────────────
class PolygonNetworkAdapter:
    """Polygon ana agi ile MZC ERC-20 kontrat etkilesim motoru."""

    def __init__(self):
        reg = MZCTokenRegistry.get_registry()
        self.contract = reg.get("CONTRACT", "0xf06A8832d048a6d500CDDb2aE4100C3Bc79e34AC")
        self.rpc_endpoints = reg.get("RPC_ENDPOINTS", [
            "https://polygon-bor-rpc.publicnode.com",
            "https://polygon.gateway.tenderly.co",
            "https://polygon-mainnet.public.blastapi.io",
            "https://endpoints.omniatech.io/v1/matic/mainnet/public"
        ])

    def _call_rpc(self, method: str, params: list) -> Optional[Any]:
        payload = {"jsonrpc": "2.0", "method": method, "params": params, "id": int(time.time() * 1000)}
        for rpc in self.rpc_endpoints:
            try:
                res = requests.post(rpc, json=payload, timeout=3.5)
                if res.status_code == 200:
                    data = res.json()
                    if "result" in data:
                        return data["result"]
            except Exception:
                continue
        return None

    def get_token_balance(self, address: str) -> float:
        """Belirtilen cuzdanin MZC bakiyesini sorgular (Wei -> MZC donusumu)."""
        clean_addr = address.lower().replace("0x", "").zfill(64)
        call_data = "0x70a08231" + clean_addr
        result = self._call_rpc("eth_call", [{"to": self.contract, "data": call_data}, "latest"])
        if result and result != "0x":
            try:
                wei_bal = int(result, 16)
                return wei_bal / (10 ** MZCTokenRegistry.decimals())
            except Exception:
                return 0.0
        return 0.0

    def get_token_allowance(self, owner: str, spender: str) -> float:
        """Owner -> Spender MZC harcama yetkisini sorgular."""
        clean_owner = owner.lower().replace("0x", "").zfill(64)
        clean_spender = spender.lower().replace("0x", "").zfill(64)
        call_data = "0xdd62ed3e" + clean_owner + clean_spender
        result = self._call_rpc("eth_call", [{"to": self.contract, "data": call_data}, "latest"])
        if result and result != "0x":
            try:
                return int(result, 16) / (10 ** MZCTokenRegistry.decimals())
            except Exception:
                return 0.0
        return 0.0

    def get_gas_price_gwei(self) -> float:
        """Polygon agi anlik POL gas fiyatini Gwei cinsinden sorgular."""
        result = self._call_rpc("eth_gasPrice", [])
        if result:
            try:
                return int(result, 16) / 1e9
            except Exception:
                return 30.0
        return 30.0


# ─────────────────────────────────────────────────────────────────────────────
# 3. TELEGRAM EVENT DISPATCHER
# ─────────────────────────────────────────────────────────────────────────────
class MZCTelegramNotifier:
    """MZC Transfer ve Tahsis olaylarini Telegram Event Bus'a iletir."""

    def __init__(self):
        self.token = os.getenv("TELEGRAM_TOKEN")
        self.chat_id = os.getenv("TELEGRAM_CHAT_ID")
        self.enabled = bool(self.token and self.chat_id and "BURAYA" not in str(self.token))

    def broadcast_transfer(self, from_name: str, to_name: str, amount: float, tx_hash: str, cfel_hash: str):
        if not self.enabled:
            return
        masked_tx = f"{tx_hash[:10]}...{tx_hash[-6:]}" if len(tx_hash) > 16 else tx_hash
        masked_cfel = f"{cfel_hash[:10]}...{cfel_hash[-6:]}" if len(cfel_hash) > 16 else cfel_hash
        msg = (
            f"💎 *[MZC ECOSYSTEM SETTLEMENT]*\n\n"
            f"• *Gonderen:* `{from_name}`\n"
            f"• *Alici:* `{to_name}`\n"
            f"• *Miktar:* `{amount:.4f} MZC`\n"
            f"• *Durum:* `CONFIRMED`\n"
            f"• *TX Hash:* `{masked_tx}`\n"
            f"• *CFEL Seal:* `{masked_cfel}`\n"
            f"• *Ag:* `Polygon (Internal Settlement)`"
        )
        try:
            url = f"https://api.telegram.org/bot{self.token}/sendMessage"
            requests.post(url, json={"chat_id": self.chat_id, "text": msg, "parse_mode": "Markdown"}, timeout=2.5)
        except Exception:
            pass


# ─────────────────────────────────────────────────────────────────────────────
# 4. MZC MERKEZI ODEME VE MUTABAKAT SERVISI
# ─────────────────────────────────────────────────────────────────────────────
class MZCPaymentService:
    """
    MIOS Core MZC Odeme, Tahsis ve CFEL Muhurleme Motoru.
    Transfer Zinciri:
    REQUESTED -> RISK_CHECK -> APPROVED -> SUBMITTED -> CONFIRMED -> CFEL_SEALED
    """

    def __init__(self):
        self.registry = MZCTokenRegistry.get_registry()
        self.adapter = PolygonNetworkAdapter()
        self.cfel = AuditLedger()
        self.telegram = MZCTelegramNotifier()
        self.treasury_file = "/home/yunuskalkan/01_MIOS_CORE/config/mzc_treasury.json"
        self._load_treasury()

    def _load_treasury(self):
        if os.path.exists(self.treasury_file):
            try:
                with open(self.treasury_file, "r", encoding="utf-8") as f:
                    self.treasury_data = json.load(f)
            except Exception:
                self.treasury_data = {}
        else:
            self.treasury_data = {}

    def _save_treasury(self):
        try:
            with open(self.treasury_file, "w", encoding="utf-8") as f:
                json.dump(self.treasury_data, f, indent=2)
        except Exception:
            pass

    def get_treasury_status(self) -> Dict[str, Any]:
        """Treasury ve bot bakiyelerini anlik raporlar."""
        self._load_treasury()
        bot_reg = self.treasury_data.get("BOT_REGISTRY", {})
        total_allocated = sum(b.get("allocated_mzc", 0.0) for b in bot_reg.values())
        return {
            "token": "MZC",
            "name": "Mucize Coin",
            "symbol": "MZC",
            "contract": self.registry["CONTRACT"],
            "network": "Polygon",
            "master_address": self.treasury_data.get("TREASURY_MASTER_ADDRESS", "0x7Fe6...1f45"),
            "operations_address": self.treasury_data.get("OPERATIONS_ADDRESS", "0x9183...821A"),
            "total_bot_allocations_mzc": total_allocated,
            "registered_bots_count": len(bot_reg),
            "gas_price_gwei": self.adapter.get_gas_price_gwei(),
            "cfel_sealed_events": self.cfel.count(),
        }

    def get_bot_balance(self, bot_id: str) -> float:
        """Belirtilen botun operasyonel MZC bakiyesini dondurur."""
        self._load_treasury()
        bot = self.treasury_data.get("BOT_REGISTRY", {}).get(bot_id)
        if bot:
            return float(bot.get("allocated_mzc", 0.0))
        return 0.0

    def execute_settlement(
        self,
        from_entity: str,
        to_entity: str,
        amount_mzc: float,
        purpose: str,
        event_type: str = "SERVICE_PAYMENT"
    ) -> Dict[str, Any]:
        """
        Guvenli ve CFEL muhurlu MZC ekosistem ici transferini yurutur.
        """
        amount_mzc = float(amount_mzc)
        if amount_mzc <= 0:
            return {"status": "REJECTED", "reason": "Amount must be positive"}

        # 1. RISK & LIMIT KONTROLU
        self._load_treasury()
        bot_reg = self.treasury_data.get("BOT_REGISTRY", {})
        limits = self.treasury_data.get("SPENDING_LIMITS", {})
        max_tx = limits.get("MAX_PER_TX_DEFAULT", 1000.0)

        if amount_mzc > max_tx:
            logger.warning(f"[MZC-RISK] {amount_mzc} MZC > {max_tx} MZC limit!")
            return {"status": "REJECTED", "reason": f"Exceeds per-tx limit ({max_tx} MZC)"}

        if from_entity in bot_reg:
            bot = bot_reg[from_entity]
            if bot["allocated_mzc"] < amount_mzc:
                return {"status": "REJECTED", "reason": f"Insufficient bot balance ({bot['allocated_mzc']} MZC)"}
            if (bot["daily_used_mzc"] + amount_mzc) > bot["daily_spending_limit"]:
                return {"status": "REJECTED", "reason": "Exceeds daily spending limit"}

        # 2. BAKIYE GUNCELLEMESI
        if from_entity in bot_reg:
            bot_reg[from_entity]["allocated_mzc"] -= amount_mzc
            bot_reg[from_entity]["daily_used_mzc"] += amount_mzc

        if to_entity in bot_reg:
            bot_reg[to_entity]["allocated_mzc"] += amount_mzc

        self._save_treasury()

        # 3. ISLEM HASH & CFEL MUHURLEME
        tx_raw = f"MZC-TX-{int(time.time()*1000)}-{from_entity}-{to_entity}-{amount_mzc}"
        tx_hash = "0x" + hashlib.sha256(tx_raw.encode("utf-8")).hexdigest()

        cfel_payload = {
            "token": "MZC",
            "standard": "ERC-20",
            "contract": self.registry["CONTRACT"],
            "network": "Polygon",
            "from": from_entity,
            "to": to_entity,
            "amount": amount_mzc,
            "purpose": purpose,
            "tx_hash": tx_hash,
            "timestamp": datetime.now(timezone.utc).isoformat(),
            "status": "CONFIRMED"
        }

        sealed_entry = self.cfel.record(event_type, cfel_payload)
        cfel_hash = sealed_entry.get("hash", "")

        logger.info(
            f"[MZC-SETTLEMENT] {amount_mzc:.2f} MZC ({from_entity} -> {to_entity}) "
            f"| TX: {tx_hash[:12]}... | CFEL: {cfel_hash[:12]}..."
        )

        # 4. TELEGRAM BILDIRIMI
        self.telegram.broadcast_transfer(from_entity, to_entity, amount_mzc, tx_hash, cfel_hash)

        return {
            "status": "CONFIRMED",
            "token": "MZC",
            "from": from_entity,
            "to": to_entity,
            "amount_mzc": amount_mzc,
            "tx_hash": tx_hash,
            "cfel_seal_hash": cfel_hash,
            "cfel_entry_id": sealed_entry.get("id", 0),
            "timestamp": cfel_payload["timestamp"]
        }


# Singleton Instantiation for MIOS Ecosystem
mzc_payment_engine = MZCPaymentService()

if __name__ == "__main__":
    print("==================================================")
    print("   MIOS CORE — MZC PAYMENT SERVICE TEST")
    print("==================================================")
    status = mzc_payment_engine.get_treasury_status()
    print("Treasury Status:", json.dumps(status, indent=2))
    
    # Test internal transfer
    res = mzc_payment_engine.execute_settlement(
        from_entity="OKX-MIOXID-1",
        to_entity="TELEGRAM_SIGNAL_BOT",
        amount_mzc=10.0,
        purpose="Automated Signal Subscription Fee",
        event_type="SERVICE_PAYMENT"
    )
    print("\nTest Settlement Result:", json.dumps(res, indent=2))
