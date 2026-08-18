package main

import (
"encoding/json"
"net/http"
"regexp"
"strconv"
"strings"
"sync"
"time"
)

type chatTask struct {
ID          string `json:"id"`
Title       string `json:"title"`
Type        string `json:"type"`
Intent      string `json:"intent"`
Status      string `json:"status"`
TargetCount int    `json:"target_count,omitempty"`
Prompt      string `json:"prompt"`
CreatedAt   string `json:"created_at"`
}

var (
chatTasksMu sync.RWMutex
chatTasks   []chatTask
chatTaskSeq uint64
)

func taskJSONResponse(w http.ResponseWriter, value any) {
w.Header().Set("Content-Type", "application/json; charset=utf-8")
_ = json.NewEncoder(w).Encode(value)
}

func registerTaskRoutes() {
http.HandleFunc("/api/tasks", func(w http.ResponseWriter, r *http.Request) {
switch r.Method {
case http.MethodGet:
chatTasksMu.RLock()
out := append([]chatTask(nil), chatTasks...)
chatTasksMu.RUnlock()

taskJSONResponse(w, map[string]any{
"status": "ok",
"tasks":  out,
})

case http.MethodPost:
var req struct {
Prompt string `json:"prompt"`
}

if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
http.Error(w, "invalid json", http.StatusBadRequest)
return
}

req.Prompt = strings.TrimSpace(req.Prompt)
if req.Prompt == "" {
http.Error(w, "prompt required", http.StatusBadRequest)
return
}

task := buildChatTask(req.Prompt)

chatTasksMu.Lock()
chatTaskSeq++
task.ID = "TASK-" + strconv.FormatUint(chatTaskSeq, 10)
chatTasks = append([]chatTask{task}, chatTasks...)
chatTasksMu.Unlock()

taskJSONResponse(w, map[string]any{
"status": "created",
"task":   task,
})

default:
http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}
})
}

func buildChatTask(prompt string) chatTask {
lower := strings.ToLower(prompt)

task := chatTask{
Title:     prompt,
Type:      "GENERAL",
Intent:    "GENERAL",
Status:    "READY",
Prompt:    prompt,
CreatedAt: time.Now().UTC().Format(time.RFC3339),
}

if strings.Contains(lower, "satış") ||
strings.Contains(lower, "satis") ||
strings.Contains(lower, "müşteri") ||
strings.Contains(lower, "musteri") ||
strings.Contains(lower, "teklif") {

task.Type = "SALES_PROPOSAL"
task.Intent = "SALES"

re := regexp.MustCompile(`([0-9]+)`)
if m := re.FindStringSubmatch(prompt); len(m) == 2 {
if n, err := strconv.Atoi(m[1]); err == nil {
task.TargetCount = n
}
}

if task.TargetCount > 0 {
task.Title = strconv.Itoa(task.TargetCount) + " müşteriye satış teklifi hazırla"
} else {
task.Title = "Satış teklifi hazırla"
}
}

return task
}

