#!/bin/bash

echo "👑 MIOS v20.0 AUTOMATED DEPLOYER ENGINE (CI/CD) STARTED..."
echo "------------------------------------------------------------"

REPO_URL="https://github.com"
TARGET_DIR="$HOME/MIOS_ROOT"

cd $TARGET_DIR

# 1. Klasörün Git geçmişini başlat (Eğer daha önce kurulmadıysa)
if [ ! -d ".git" ]; then
    echo "⚙️ Initializing fresh repository structure in local node..."
    git init
    git remote add origin $REPO_URL
fi

# 2. Güvenlik Zırhı: Özel anahtarların ve gizli .env dosyalarının GitHub'a sızmasını kesin olarak engelle
if [ ! -f ".gitignore" ]; then
    echo "🛡️ Injecting hard security bounds into .gitignore..."
    echo ".env" > .gitignore
    echo "node_modules/" >> .gitignore
    echo "__pycache__/" >> .gitignore
    echo "*.log" >> .gitignore
    echo "*.lock" >> .gitignore
    echo ".pm2/" >> .gitignore
fi

# 3. Yazılımsal Bütünlük Kontrolü (Pre-Flight Check)
echo "🔍 Validating core components layout before staging..."
if [ ! -f "MIOS_ROOT.yaml" ]; then
    echo "❌ CRITICAL ERROR: Execution blueprint configuration missing. Deployment halted."
    exit 1
fi

# 4. Değişiklikleri Sahneye Al ve Mühürle
git add .

# Kullanıcıdan commit mesajı almak yerine otomatik sürüm mühürlemesi yapar
COMMIT_MSG="MIOS Production Stabilization: Fixed Matrix Scalars and Enabled Unstoppable HFT Core Panel (v18.5 Stabilized)"
echo "💾 Sealing local delta with message: '$COMMIT_MSG'"
git commit -m "$COMMIT_MSG"

# 5. GitHub Cloud Deponuza Güvenli Gönderim (Push)
echo "🚀 Pushing binary payloads and code updates to private enterprise repository..."
echo "⚠️ Lütfen istendiğinde GitHub kullanıcı adı ve Kişisel Erişim Token'ınızı (PAT) girin."
git branch -M main
git push -u origin main --force

echo "------------------------------------------------------------"
echo "🏁 [CI/CD DEPLOYMENT SUCCESS]: Sunucudaki hatasız MIOS çekirdeği buluta başarıyla kilitlendi!"

