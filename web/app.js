const $ = (s) => document.querySelector(s);

async function checkHealth() {
  try {
    const r = await fetch("/api/health");
    const data = await r.json();
    $("#health").innerHTML =
      `<span style="color:#22c55e">● MIOS API ONLINE</span><br>` +
      `<small>${data.status || "ok"}</small>`;
  } catch {
    $("#health").innerHTML =
      `<span style="color:#eab308">● API bağlantısı kontrol edilmeli</span>`;
  }
}

function sendMessage(text) {
  text = (text || $("#prompt").value).trim();
  if (!text) return;

  const box = $("#messages");

  box.insertAdjacentHTML("beforeend", `
    <div class="message user" style="margin:18px 0 18px auto;justify-content:flex-end">
      <div style="background:#1d2530;border:1px solid #303a48;padding:10px 14px;border-radius:10px;max-width:70%">
        ${escapeHtml(text)}
      </div>
    </div>
  `);

  box.insertAdjacentHTML("beforeend", `
    <div class="message bot">
      <div class="msg-icon">✦</div>
      <div>
        <strong>ChatMIOS</strong>
        <p>Görevi aldım. MIOS çalışma akışına hazırlıyorum:</p>
        <p><b>Intent → Task → Guard → Execution → Verification → Evidence</b></p>
        <p style="color:#8d98a8">Bu ilk sürümde gerçek yürütme için gerekli MIOS bağlantı katmanını sonraki aşamada bağlayacağız.</p>
      </div>
    </div>
  `);

  $("#prompt").value = "";
  $("#taskCount").textContent =
    String(Number($("#taskCount").textContent) + 1);
  box.scrollTop = box.scrollHeight;
}

function escapeHtml(value) {
  const d = document.createElement("div");
  d.textContent = value;
  return d.innerHTML;
}



checkHealth();


/* CHATMIOS_TASK_API_V1 */
(() => {
  const prompt = document.getElementById("prompt");
  const send = document.getElementById("send");
  if (!prompt || !send) return;

  const chatCard = document.querySelector(".chat-card");
  const tasksBox = document.querySelector(".tasks");
  const taskCount = document.getElementById("taskCount");

  function esc(value) {
    const d = document.createElement("div");
    d.textContent = String(value ?? "");
    return d.innerHTML;
  }

  function addTaskCard(task) {
    if (!tasksBox) return;

    const old = tasksBox.querySelector(".chat-task-live");
    if (old) old.remove();

    const card = document.createElement("div");
    card.className = "task pending chat-task-live";
    card.innerHTML = `
      <div>
        <strong>${esc(task.title)}</strong>
        <small>${esc(task.type)} · ${esc(task.status)}</small>
      </div>
    `;

    const newTaskButton = tasksBox.querySelector(".new-task");
    if (newTaskButton) {
      newTaskButton.before(card);
    } else {
      tasksBox.appendChild(card);
    }

    if (taskCount) {
      const current = Number(taskCount.textContent || 0);
      taskCount.textContent = String(current + 1);
    }
  }

  function addAssistantMessage(task) {
    if (!chatCard) return;

    const body = chatCard.querySelector(".chat-body") ||
                 chatCard.querySelector(".messages") ||
                 chatCard;

    const item = document.createElement("div");
    item.className = "chat-message assistant chat-task-response";
    item.innerHTML = `
      <div class="message-avatar">✦</div>
      <div class="message-content">
        <strong>ChatMIOS</strong>
        <p>Görevi aldım ve çalışma akışına hazırladım.</p>
        <p><strong>${esc(task.title)}</strong></p>
        <small>Intent → Task → Guard → Execution → Verification → Evidence</small>
      </div>
    `;

    body.appendChild(item);
  }

  async function createTask() {
    const text = prompt.value.trim();
    if (!text) return;

    send.disabled = true;
    send.textContent = "İŞLENİYOR...";

    try {
      const response = await fetch("/api/tasks", {
        method: "POST",
        headers: {
          "Content-Type": "application/json"
        },
        body: JSON.stringify({ prompt: text })
      });

      const data = await response.json();

      if (!response.ok || !data.task) {
        throw new Error(data.error || "Görev oluşturulamadı");
      }

      addTaskCard(data.task);
      addAssistantMessage(data.task);

      prompt.value = "";
    } catch (err) {
      console.error("ChatMIOS task error:", err);
      alert("Görev oluşturulamadı: " + err.message);
    } finally {
      send.disabled = false;
      send.textContent = "GÖNDER ↑";
    }
  }

  send.addEventListener("click", createTask);

document.querySelectorAll(".suggestions button").forEach(btn => {
  btn.addEventListener("click", () => {
    prompt.value = btn.textContent.trim();
    createTask();
  });
});

document.querySelector(".new-task")?.addEventListener("click", () => {
  prompt.focus();
  prompt.scrollIntoView({ behavior: "smooth", block: "center" });
});

  prompt.addEventListener("keydown", event => {
    if (event.key === "Enter" && !event.shiftKey) {
      event.preventDefault();
      createTask();
    }
  });

  async function loadTasks() {
    try {
      const response = await fetch("/api/tasks", {
        cache: "no-store"
      });

      const data = await response.json();

      if (!response.ok || !Array.isArray(data.tasks)) {
        throw new Error("Görevler alınamadı");
      }

      tasksBox.querySelectorAll(".chat-task-live").forEach(el => el.remove());

      if (taskCount) {
        taskCount.textContent = "0";
      }

      [...data.tasks].reverse().forEach(task => {
        addTaskCard(task);
      });

      console.log("ChatMIOS tasks loaded:", data.tasks.length);
    } catch (err) {
      console.error("ChatMIOS task load error:", err);
    }
  }

  loadTasks();
})();




/* CHATMIOS_PANEL_NAV_V1 */
(() => {
  const navButtons = document.querySelectorAll(".nav");
  if (!navButtons.length) return;

  const chatCard = document.querySelector(".chat-card");
  const tasksAside = document.querySelector(".tasks");

  async function api(path) {
    const response = await fetch(path, { cache: "no-store" });
    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.error || `${path} failed`);
    }

    return data;
  }

  function showPanel(title, content) {
    if (!chatCard) return;

    const messages = chatCard.querySelector(".messages");
    if (!messages) return;

    messages.innerHTML = `
      <div class="message bot">
        <div class="msg-icon">✦</div>
        <div>
          <strong>ChatMIOS · ${title}</strong>
          ${content}
        </div>
      </div>
    `;

    messages.scrollTop = messages.scrollHeight;
  }

  async function openTasks() {
    const data = await api("/api/tasks");

    const rows = (data.tasks || []).map(task => `
      <div style="padding:12px 0;border-bottom:1px solid #303a48">
        <strong>${escapePanel(task.title)}</strong>
        <br>
        <small>${escapePanel(task.type)} · ${escapePanel(task.status)}</small>
      </div>
    `).join("");

    showPanel(
      "Görevler",
      rows || "<p>Henüz görev bulunmuyor.</p>"
    );
  }

  async function openBusiness() {
    const data = await api("/api/trading/status");

    showPanel("İş", `
      <p>Trading / İş durumu</p>
      <p><b>Durum:</b> ${escapePanel(data.state)}</p>
      <p><b>Ağ:</b> ${escapePanel(data.network)}</p>
      <p><b>Mod:</b> ${escapePanel(data.mode)}</p>
      <p><b>Piyasa:</b> ${escapePanel(data.market)}</p>
    `);
  }

  async function openFinance() {
    const data = await api("/api/wallets");

    showPanel("Finans", `
      <p>MIOS wallet / finans verisi API'den alındı.</p>
      <pre style="white-space:pre-wrap;max-height:320px;overflow:auto">${escapePanel(JSON.stringify(data, null, 2))}</pre>
    `);
  }

  async function openCore() {
    const [health, panels, notVerified] = await Promise.all([
      api("/api/health"),
      api("/api/panels"),
      api("/api/panels/not-verified")
    ]);

    showPanel("MIOS Core", `
      <p><b>Health:</b> ${escapePanel(health.status || "unknown")}</p>
      <p><b>Paneller:</b> ${Array.isArray(panels) ? panels.length : 0}</p>
      <p><b>Not Verified:</b> ${Array.isArray(notVerified) ? notVerified.length : 0}</p>
    `);
  }

  function escapePanel(value) {
    const d = document.createElement("div");
    d.textContent = String(value ?? "");
    return d.innerHTML;
  }

  navButtons.forEach((button, index) => {
    button.addEventListener("click", async () => {
      navButtons.forEach(x => x.classList.remove("active"));
      button.classList.add("active");

      try {
        if (index === 0) {
          location.reload();
          return;
        }

        if (index === 1) {
          showPanel(
            "Sohbet",
            "<p>ChatMIOS sohbet çalışma alanı hazır.</p><p>Görevini aşağıdaki alandan verebilirsin.</p>"
          );
          return;
        }

        if (index === 2) {
          await openTasks();
          return;
        }

        if (index === 3) {
          await openBusiness();
          return;
        }

        if (index === 4) {
          await openFinance();
          return;
        }

        if (index === 5) {
          await openCore();
          return;
        }
      } catch (err) {
        console.error("ChatMIOS panel error:", err);

        showPanel(
          "Hata",
          `<p style="color:#eab308">${escapePanel(err.message)}</p>`
        );
      }
    });
  });
})();

