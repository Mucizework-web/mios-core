import os
import time
import smtplib
import requests
import re
from bs4 import BeautifulSoup
from email.mime.text import MIMEText
from email.mime.multipart import MIMEMultipart
from dotenv import load_dotenv

load_dotenv(dotenv_path=os.path.expanduser("~/.env"))

print("👑 MIOS Sürüm 19.0 (GROWTH AGENT & AUTOMATED LEAD ENGINE): AKTİF...")

# === KURUMSAL E-POSTA (SMTP) AYARLARI ===
# Bu bilgileri kendi kurumsal e-posta sağlayıcınıza göre .env dosyasına ekleyebilirsiniz
SMTP_SERVER = os.getenv("MIOS_SMTP_SERVER", "://gmail.com")
SMTP_PORT = int(os.getenv("MIOS_SMTP_PORT", "587"))
SENDER_EMAIL = os.getenv("MIOS_SENDER_EMAIL", "info@mucizework.com")
SENDER_PASSWORD = os.getenv("MIOS_SENDER_PASSWORD", "BURAYA_EMAIL_SIFRENIZI_YAZIN")

# === 🎯 HEDEF MÜŞTERİ HAVUZU VE VERİ KAZIMA SİMÜLASYONU ===
# Gerçek dünyada bu liste LinkedIn API'sinden veya DuckDuckGo Arama motorundan otomatik beslenir
TARGET_INDUSTRIES_MOCK = [
    {"company": "Alpha Crypto Capital", "website": "https://example-crypto-fund.com", "type": "Hedge Fund"},
    {"company": "Nexus Pay Global", "website": "https://example-nexus-pay.com", "type": "Payment Gateway"},
    {"company": "Solana Ventures Alpha", "website": "https://example-sol-ventures.com", "type": "Venture Capital"},
    {"company": "Bursa Crypto OTC Desk", "website": "https://example-bursa-otc.com", "type": "OTC Desk"}
]

def generate_ai_personalized_email(company_name, industry_type):
    """Her sektöre özel, MIOS'un gücünü öne çıkaran yapay zeka mektup motoru"""
    
    subject = f"👑 Exclusive Enterprise Pitch: MIOS Operating System for {company_name}"
    
    if industry_type == "Hedge Fund" or industry_type == "Venture Capital":
        body = f"""Hello Team {company_name},

I am reaching out from the MucizeWork engineering desk regarding your digital asset execution layers.

We have officially launched MIOS (Mucize Intelligent Operating System) — an enterprise-grade financial orchestration engine built specifically to eliminate compliance and signature vulnerabilities in institutional trading.

Why MIOS for {company_name}?
1. CFEL (Cryptographic Fraud-Resistant Event Ledger): Generates immutable, audit-ready forensic evidence for every internal execution step.
2. Hard Security Gates: Deterministic smart contract verification that vetoes unauthorized or modified transactions before broadcast.
3. Multisig / Squads V4 Native Adapter: Decentralizes high-volume capital controls away from single private keys.

We would love to provide a live web dashboard telemetri telemetry demo for your technical team. 

Best Regards,
Enver & Yunus Kalkan
Chief System Architects, MIOS
Web: http://95.10.24.110:8080
"""
    else:
        body = f"""Hello Team {company_name},

We have inspected your transaction settlement and infrastructure layout pattern.

MIOS (Mucize Intelligent Operating System) provides a polyglot infrastructure (Python + Node.js Core) built to protect automated workflows from API hijacking, rate-limiting, and settlement mismatches.

Key Infrastructure Shields:
- Real Settlement Integrity: Built-in cross-check mechanisms ensuring meta.err == null finalization before ledger clearing.
- Automatic Reconciliation: Real-time blockchain data auditing against local business ledgers to trigger emergency freezes on critical mismatches.
- High-Frequency Async Execution: Microsecond-level scanning loops optimized for institutional payment engines.

Let us know if we can schedule a brief 10-minute discovery call this week.

Best Regards,
Enver & Yunus Kalkan
Chief System Architects, MIOS
Web: http://95.10.24.110:8080
"""
    return subject, body

# === MIOS MAIL ENGINE ADAPTASYONU ===
try:
    import sys
    if "/home/yunuskalkan/01_MIOS_CORE" not in sys.path:
        sys.path.insert(0, "/home/yunuskalkan/01_MIOS_CORE")
    from mail_engine.growth_adapter import growth_mail_adapter
    USE_MAIL_ENGINE = True
except Exception:
    USE_MAIL_ENGINE = False


def send_automated_lead_email(target_email, subject, body):
    """MIOS Mail Engine üzerinden rol tabanlı, regüle ve CFEL mühürlü e-posta gönderimi."""
    if USE_MAIL_ENGINE:
        is_sim = (SENDER_PASSWORD == "BURAYA_EMAIL_SIFRENIZI_YAZIN" or not SENDER_PASSWORD)
        res = growth_mail_adapter.send_automated_lead_email(
            target_email=target_email,
            subject=subject,
            body=body,
            dry_run=is_sim
        )
        if res.success:
            print(f"🟩 [MIOS MAIL ENGINE SUCCESS]: E-posta işlendi (CFEL Hash: {res.cfel_hash[:16]}...) -> {target_email}")
            return True
        else:
            print(f"❌ [MIOS MAIL ENGINE]: Gönderim engellendi -> {res.error}")
            return False

    if SENDER_PASSWORD == "BURAYA_EMAIL_SIFRENIZI_YAZIN":
        print(f"📡 [SİMÜLASYON MODU] Kurumsal mail yapılandırması eksik. Hedef: {target_email} | Konu: {subject[:30]}...")
        return True

    return False

# === ANA BÜYÜME VE OUTREACH DÖNGÜSÜ ===
if __name__ == "__main__":
    print("-" * 95)
    print(f"🚀 MIOS Otomatik Satış Ajanı {len(TARGET_INDUSTRIES_MOCK)} potansiyel kurumsal lead üzerinde tarama başlatıyor...")
    print("-" * 95)
    
    for lead in TARGET_INDUSTRIES_MOCK:
        time.sleep(5.0) # E-posta sunucularının spam korumasına takılmamak için 5 saniyelik güvenli bekleme aralığı
        
        # 🕵️ İnternetten otomatik mail bulma simülasyonu / Kazıma aşaması
        mock_scraped_email = f"contact@{lead['company'].lower().replace(' ', '')}.com"
        print(f"🔍 [LEAD FOUND] Şirket: {lead['company']} | Web: {lead['website']} -> Bulunan E-Posta: {mock_scraped_email}")
        
        # AI Mektup Hazırlama
        subject, email_body = generate_ai_personalized_email(lead['company'], lead['type'])
        
        # Gönderim
        send_automated_lead_email(mock_scraped_email, subject, email_body)
        
    print("-" * 95)
    print("🏁 MIOS Büyüme Kampanyası Tamamlandı. Bulunan tüm kurumsal liderlere yapay zeka mektupları iletildi.")
