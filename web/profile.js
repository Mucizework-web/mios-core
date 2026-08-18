(() => {
  const KEY = "chatmios_profile";

  const getProfile = () => {
    try {
      return JSON.parse(localStorage.getItem(KEY) || "null");
    } catch {
      return null;
    }
  };

  const names = {
    business: "İş / Şirket",
    freelance: "Freelancer",
    student: "Öğrenci",
    education: "Eğitim",
    finance: "Finans / Web3",
    research: "Araştırma",
    personal: "Kişisel"
  };

  function updateText() {
    const p = getProfile();
    if (!p) return;

    const workspace = names[p.workspace] || "MIOS Çalışma Alanı";
    const title = p.title || p.job || workspace;

    // Sayfadaki Misafir alanlarını bul
    document.querySelectorAll("*").forEach(el => {
      if (el.children.length === 0) {
        const text = el.textContent.trim();

        if (text === "Misafir") {
          el.textContent = p.name;
        }

        if (text === "Bugün ne yapmak istiyorsun?") {
          el.textContent = `${p.name}, bugün ne yapmak istiyorsun?`;
        }

        if (text === "MIOS ÇALIŞMA ALANI") {
          el.textContent = workspace.toUpperCase();
        }

        if (text === "Profilini tamamla") {
          el.textContent = "Profil tamamlandı";
        }

        if (text === "Ünvan ve çalışma alanını") {
          el.textContent = `${title} · ${workspace}`;
        }
      }
    });

    // FREE alanı
    document.querySelectorAll("*").forEach(el => {
      if (el.children.length === 0 && el.textContent.trim() === "MIOS çalışma alanı") {
        el.textContent = `${workspace} çalışma alanı`;
      }
    });
  }

  window.ChatMIOSProfile = {
    get: getProfile,
    refresh: updateText
  };

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", updateText);
  } else {
    updateText();
  }

  // Ana uygulama sonradan DOM oluşturuyorsa tekrar uygula
  const observer = new MutationObserver(() => updateText());
  observer.observe(document.body, {
    childList: true,
    subtree: true
  });
})();
