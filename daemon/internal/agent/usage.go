package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// UsageRecord tracks token consumption and estimated cost for an agent or subagent turn.
type UsageRecord struct {
	ID               string  `json:"id"`
	Timestamp        int64   `json:"timestamp"` // Unix seconds
	ConvID           string  `json:"conv_id"`
	Workspace        string  `json:"workspace"`
	Model            string  `json:"model"`
	Provider         string  `json:"provider"`
	InputTokens      int     `json:"input_tokens"`
	OutputTokens     int     `json:"output_tokens"`
	CacheReadTokens  int     `json:"cache_read_tokens,omitempty"`
	CacheWriteTokens int     `json:"cache_write_tokens,omitempty"`
	TotalTokens      int     `json:"total_tokens"`
	CostUSD          float64 `json:"cost_usd"`
	CacheSavedUSD    float64 `json:"cache_saved_usd,omitempty"`
}

var (
	usageLedgerMu       sync.RWMutex
	testUsageLedgerOnce sync.Once
	testUsageLedgerPath string
)

func usageLedgerFilePath() string {
	if override := strings.TrimSpace(os.Getenv("PANJ_USAGE_LEDGER_PATH")); override != "" {
		return override
	}
	exeName := strings.ToLower(filepath.Base(os.Args[0]))
	if strings.HasSuffix(exeName, ".test.exe") || strings.HasSuffix(exeName, ".test") || strings.Contains(exeName, "_test") {
		testUsageLedgerOnce.Do(func() {
			tmpDir, _ := os.MkdirTemp("", "panj_test_ledger_*")
			testUsageLedgerPath = filepath.Join(tmpDir, "usage_ledger.json")
		})
		if testUsageLedgerPath != "" {
			return testUsageLedgerPath
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".panj", "usage", "usage_ledger.json")
}

func loadUsageLedgerLocked() ([]UsageRecord, error) {
	filePath := usageLedgerFilePath()
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return make([]UsageRecord, 0), nil
		}
		return nil, err
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if len(strings.TrimSpace(string(data))) == 0 {
		return make([]UsageRecord, 0), nil
	}
	var records []UsageRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, err
	}
	return records, nil
}

func saveUsageLedgerLocked(records []UsageRecord) error {
	filePath := usageLedgerFilePath()
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, data, 0644)
}

// EstimateModelCostUSD returns estimated cost in USD along with input and output rates per 1M tokens.
func EstimateModelCostUSD(model, provider string, inputTokens, outputTokens int) (costUSD float64, inputRatePer1M float64, outputRatePer1M float64) {
	lowerModel := strings.ToLower(model)
	lowerProvider := strings.ToLower(provider)

	// Local models (free)
	if lowerProvider == "llamacpp" || lowerProvider == "lmstudio" || (lowerProvider == "ollama" && !strings.HasSuffix(lowerModel, ":cloud")) {
		return 0.0, 0.0, 0.0
	}

	switch {
	case strings.Contains(lowerModel, "claude-opus-5-5") || strings.Contains(lowerModel, "claude-opus-5.5"):
		inputRatePer1M = 4.00
		outputRatePer1M = 20.00
	case strings.Contains(lowerModel, "claude-sonnet-5-5") || strings.Contains(lowerModel, "claude-sonnet-5.5"):
		inputRatePer1M = 2.00
		outputRatePer1M = 10.00
	case strings.Contains(lowerModel, "claude-haiku-5-5") || strings.Contains(lowerModel, "claude-haiku-5.5"):
		inputRatePer1M = 0.10
		outputRatePer1M = 0.50
	case strings.Contains(lowerModel, "claude-opus"):
		inputRatePer1M = 15.00
		outputRatePer1M = 75.00
	case strings.Contains(lowerModel, "claude-sonnet"):
		inputRatePer1M = 3.00
		outputRatePer1M = 15.00
	case strings.Contains(lowerModel, "claude-haiku"):
		inputRatePer1M = 0.80
		outputRatePer1M = 4.00
	case strings.Contains(lowerModel, "gpt-6.3") || strings.Contains(lowerModel, "gpt-6-astra") || strings.Contains(lowerModel, "astra"):
		inputRatePer1M = 16.00
		outputRatePer1M = 50.00
	case strings.Contains(lowerModel, "gemini-4-carbon") || strings.Contains(lowerModel, "gemini-4-neon") || strings.Contains(lowerModel, "gemini-4-argon") || strings.Contains(lowerModel, "gemini-2.5-pro") || (strings.Contains(lowerModel, "gemini") && strings.Contains(lowerModel, "pro")):
		inputRatePer1M = 1.25
		outputRatePer1M = 10.00
	case strings.Contains(lowerModel, "gemini-3.8-flash") || (strings.Contains(lowerModel, "gemini") && strings.Contains(lowerModel, "flash")):
		inputRatePer1M = 0.15
		outputRatePer1M = 0.60
	case strings.HasPrefix(lowerModel, "gpt-5") || strings.HasPrefix(lowerModel, "o3") || strings.Contains(lowerModel, "gpt-5") || strings.Contains(lowerModel, "o3"):
		inputRatePer1M = 2.50
		outputRatePer1M = 10.00
	case strings.Contains(lowerModel, "qwen3.8-max") || (strings.Contains(lowerModel, "qwen") && strings.Contains(lowerModel, "max")):
		inputRatePer1M = 1.60
		outputRatePer1M = 6.40
	case strings.Contains(lowerModel, "qwen3.8-flash") || (strings.Contains(lowerModel, "qwen") && (strings.Contains(lowerModel, "flash") || strings.Contains(lowerModel, "plus"))):
		inputRatePer1M = 0.15
		outputRatePer1M = 0.60
	case strings.Contains(lowerModel, "kimi"):
		inputRatePer1M = 1.00
		outputRatePer1M = 3.00
	case strings.HasSuffix(lowerModel, ":cloud"):
		inputRatePer1M = 0.40
		outputRatePer1M = 1.20
	default:
		inputRatePer1M = 1.00
		outputRatePer1M = 3.00
	}

	costUSD = (float64(inputTokens)/1000000.0)*inputRatePer1M + (float64(outputTokens)/1000000.0)*outputRatePer1M
	return costUSD, inputRatePer1M, outputRatePer1M
}

// EstimateModelCostWithCacheUSD calculates cache-aware cost and estimated savings from prompt caching.
// inputTokens is total prompt tokens (including cacheReadTokens and cacheWriteTokens).
func EstimateModelCostWithCacheUSD(model, provider string, inputTokens, outputTokens, cacheReadTokens, cacheWriteTokens int) (costUSD, savedUSD, inputRatePer1M, outputRatePer1M float64) {
	baseCost, inRate, outRate := EstimateModelCostUSD(model, provider, inputTokens, outputTokens)
	if inRate <= 0 || (cacheReadTokens <= 0 && cacheWriteTokens <= 0) {
		return baseCost, 0.0, inRate, outRate
	}

	lower := strings.ToLower(model)
	readMult := 0.10
	writeMult := 1.00
	switch {
	case strings.Contains(lower, "claude-opus-5-5") || strings.Contains(lower, "claude-opus-5.5") ||
		strings.Contains(lower, "claude-sonnet-5-5") || strings.Contains(lower, "claude-sonnet-5.5") ||
		strings.Contains(lower, "claude-haiku-5-5") || strings.Contains(lower, "claude-haiku-5.5"):
		readMult = 0.05
		writeMult = 1.25
	case strings.Contains(lower, "claude"):
		readMult = 0.10
		writeMult = 1.25
	case strings.Contains(lower, "gemini"):
		readMult = 0.25
		writeMult = 1.00
	}

	if cacheReadTokens < 0 {
		cacheReadTokens = 0
	}
	if cacheWriteTokens < 0 {
		cacheWriteTokens = 0
	}
	uncachedIn := inputTokens - cacheReadTokens - cacheWriteTokens
	if uncachedIn < 0 {
		uncachedIn = 0
	}

	actualInCost := (float64(uncachedIn)/1000000.0)*inRate +
		(float64(cacheReadTokens)/1000000.0)*(inRate*readMult) +
		(float64(cacheWriteTokens)/1000000.0)*(inRate*writeMult)
	outCost := (float64(outputTokens) / 1000000.0) * outRate
	costUSD = actualInCost + outCost
	savedUSD = baseCost - costUSD
	if savedUSD < 0 {
		savedUSD = 0
	}
	return costUSD, savedUSD, inRate, outRate
}

// GetModelContextLimit determines model context window limit in tokens.
func GetModelContextLimit(model string, override int) int {
	if override > 0 {
		return override
	}
	lower := strings.ToLower(model)
	switch {
	case strings.Contains(lower, "gemini") ||
		strings.Contains(lower, "claude-opus-5-5") || strings.Contains(lower, "claude-opus-5.5") ||
		strings.Contains(lower, "claude-sonnet-5-5") || strings.Contains(lower, "claude-sonnet-5.5") ||
		strings.Contains(lower, "claude-haiku-5-5") || strings.Contains(lower, "claude-haiku-5.5") ||
		strings.Contains(lower, "gpt-6") || strings.Contains(lower, "astra") ||
		strings.Contains(lower, "qwen4") || strings.Contains(lower, "qwen3.8-flash") ||
		strings.Contains(lower, "deepseek-v4") || strings.Contains(lower, "deepseek-flash") || strings.Contains(lower, "dsflash") ||
		strings.Contains(lower, "glm-5.3") || strings.Contains(lower, "kimi-k3") ||
		strings.Contains(lower, "mistral-large-4") || strings.Contains(lower, "minimax-m2.7") ||
		strings.Contains(lower, "grok-4.3") || strings.Contains(lower, "grok-4.20"):
		return 1000000
	case strings.Contains(lower, "grok-4.7") || strings.Contains(lower, "grok-4.5"):
		return 500000
	case strings.Contains(lower, "deepseek-r1") || strings.Contains(lower, "qwen3") || strings.Contains(lower, "kimi") || strings.Contains(lower, "glm-5") || strings.Contains(lower, "grok-4") || strings.HasSuffix(lower, ":cloud"):
		return 262144
	case strings.Contains(lower, "claude") || strings.Contains(lower, "gpt-5") || strings.Contains(lower, "o3") || strings.Contains(lower, "o4"):
		return 200000
	case strings.Contains(lower, "qwen"):
		return 131072
	default:
		return 32768
	}
}

// RecordUsage appends a new usage record to the local usage ledger.
func (hm *HarnessManager) RecordUsage(rec UsageRecord) {
	usageLedgerMu.Lock()
	defer usageLedgerMu.Unlock()

	records, _ := loadUsageLedgerLocked()
	records = append(records, rec)
	_ = saveUsageLedgerLocked(records)
}

// ensureUsageBackfilledLocked scans existing conversations to seed missing historical turns into the ledger.
func (hm *HarnessManager) ensureUsageBackfilledLocked(records []UsageRecord) []UsageRecord {
	seenConvs := make(map[string]bool)
	for _, r := range records {
		seenConvs[r.ConvID] = true
	}

	hm.mu.RLock()
	convs, _ := hm.state["conversations"].([]any)
	hm.mu.RUnlock()

	var newRecords []UsageRecord
	for _, c := range convs {
		cm, ok := c.(map[string]any)
		if !ok {
			continue
		}
		cID := fmt.Sprint(cm["id"])
		if cID == "" || seenConvs[cID] {
			continue
		}
		seenConvs[cID] = true

		cModel := fmt.Sprint(cm["model"])
		if cModel == "" || cModel == "<nil>" {
			if hm.settings != nil {
				cModel = hm.settings.Model
			} else {
				cModel = "claude-sonnet-3-5"
			}
		}
		cProvider := ""
		if hm.settings != nil {
			cProvider = hm.settings.Provider
		}
		cWS := fmt.Sprint(cm["workspace"])
		ts := getInt64(cm["updated_at"])
		if ts == 0 {
			ts = getInt64(cm["created_at"])
		}
		if ts == 0 {
			ts = time.Now().Unix()
		}

		turns, _ := cm["turns"].([]any)
		for idx, t := range turns {
			tm, ok := t.(map[string]any)
			if !ok {
				continue
			}
			role := fmt.Sprint(tm["role"])
			if role != "agent" {
				continue
			}

			text := fmt.Sprint(tm["text"])
			thinking := fmt.Sprint(tm["thinking"])
			var toolLen int
			if tcs, ok := tm["tool_calls"].([]any); ok {
				for _, tc := range tcs {
					if b, err := json.Marshal(tc); err == nil {
						toolLen += len(b)
					}
				}
			}

			inTokens := 0
			outTokens := 0

			if stats, ok := tm["stats"].(map[string]any); ok {
				inTokens = getInt(stats, "tokens_in")
				outTokens = getInt(stats, "tokens_out")
			}
			if inTokens == 0 {
				inTokens = 2500
			}
			if outTokens == 0 {
				outTokens = (len(text) + len(thinking) + toolLen) / 4
				if outTokens < 20 {
					outTokens = 20
				}
			}

			cost, _, _ := EstimateModelCostUSD(cModel, cProvider, inTokens, outTokens)
			newRecords = append(newRecords, UsageRecord{
				ID:           fmt.Sprintf("backfill_%s_%d", cID, idx),
				Timestamp:    ts,
				ConvID:       cID,
				Workspace:    cWS,
				Model:        cModel,
				Provider:     cProvider,
				InputTokens:  inTokens,
				OutputTokens: outTokens,
				TotalTokens:  inTokens + outTokens,
				CostUSD:      cost,
			})
		}
	}

	if len(newRecords) > 0 {
		records = append(records, newRecords...)
		_ = saveUsageLedgerLocked(records)
	}

	return records
}

type usageBucket struct {
	InputTokens      int     `json:"input_tokens"`
	OutputTokens     int     `json:"output_tokens"`
	CacheReadTokens  int     `json:"cache_read_tokens"`
	CacheWriteTokens int     `json:"cache_write_tokens"`
	TotalTokens      int     `json:"total_tokens"`
	CostUSD          float64 `json:"cost_usd"`
	CacheSavedUSD    float64 `json:"cache_saved_usd"`
	TurnsCount       int     `json:"turns_count"`
}

func (b *usageBucket) add(r UsageRecord) {
	b.InputTokens += r.InputTokens
	b.OutputTokens += r.OutputTokens
	b.CacheReadTokens += r.CacheReadTokens
	b.CacheWriteTokens += r.CacheWriteTokens
	b.TotalTokens += r.TotalTokens
	b.CostUSD += r.CostUSD
	b.CacheSavedUSD += r.CacheSavedUSD
	b.TurnsCount++
}

func (b *usageBucket) cacheHitPct() float64 {
	if b.InputTokens <= 0 || b.CacheReadTokens <= 0 {
		return 0
	}
	pct := (float64(b.CacheReadTokens) / float64(b.InputTokens)) * 100.0
	if pct > 100 {
		pct = 100
	}
	return math.Round(pct*10) / 10
}

func (b *usageBucket) toMap() map[string]any {
	return map[string]any{
		"input_tokens":       b.InputTokens,
		"output_tokens":      b.OutputTokens,
		"cache_read_tokens":  b.CacheReadTokens,
		"cache_write_tokens": b.CacheWriteTokens,
		"cache_hit_pct":      b.cacheHitPct(),
		"cache_saved_usd":    math.Round(b.CacheSavedUSD*10000) / 10000,
		"total_tokens":       b.TotalTokens,
		"cost_usd":           math.Round(b.CostUSD*10000) / 10000,
		"turns_count":        b.TurnsCount,
	}
}

// GetUsageSummary returns bucketed usage metrics and clean markdown breakdown.
func (hm *HarnessManager) GetUsageSummary(convID string) map[string]any {
	usageLedgerMu.Lock()
	records, _ := loadUsageLedgerLocked()
	records = hm.ensureUsageBackfilledLocked(records)
	usageLedgerMu.Unlock()

	targetConvID := strings.TrimSpace(convID)
	convTitleByID := make(map[string]string)
	hm.mu.RLock()
	if actID, ok := hm.state["active_conversation_id"].(string); ok && targetConvID == "" {
		targetConvID = actID
	}
	if convs, ok := hm.state["conversations"].([]any); ok {
		for _, c := range convs {
			if cm, ok := c.(map[string]any); ok {
				id := strings.TrimSpace(fmt.Sprint(cm["id"]))
				title := strings.TrimSpace(fmt.Sprint(cm["title"]))
				if id != "" && title != "" && title != "<nil>" {
					convTitleByID[id] = title
				}
			}
		}
	}
	hm.mu.RUnlock()

	now := time.Now()
	nowUnix := now.Unix()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Unix()
	startOfWeek := nowUnix - 7*86400
	startOfMonth := nowUnix - 30*86400
	startOfYear := nowUnix - 365*86400

	var sessionBucket, dayBucket, weekBucket, monthBucket, yearBucket, allTimeBucket usageBucket

	type modelKey struct {
		Model    string
		Provider string
	}
	modelBuckets := make(map[modelKey]*usageBucket)

	for _, r := range records {
		allTimeBucket.add(r)

		if r.Timestamp >= startOfYear {
			yearBucket.add(r)
		}
		if r.Timestamp >= startOfMonth {
			monthBucket.add(r)
		}
		if r.Timestamp >= startOfWeek {
			weekBucket.add(r)
		}
		if r.Timestamp >= startOfDay {
			dayBucket.add(r)
		}
		if targetConvID != "" && r.ConvID == targetConvID {
			sessionBucket.add(r)
		}

		key := modelKey{Model: r.Model, Provider: r.Provider}
		if key.Model == "" {
			key.Model = "unknown"
		}
		if _, ok := modelBuckets[key]; !ok {
			modelBuckets[key] = &usageBucket{}
		}
		modelBuckets[key].add(r)
	}

	var byModel []map[string]any
	for key, b := range modelBuckets {
		byModel = append(byModel, map[string]any{
			"model":              key.Model,
			"provider":           key.Provider,
			"input_tokens":       b.InputTokens,
			"output_tokens":      b.OutputTokens,
			"cache_read_tokens":  b.CacheReadTokens,
			"cache_write_tokens": b.CacheWriteTokens,
			"cache_hit_pct":      b.cacheHitPct(),
			"cache_saved_usd":    math.Round(b.CacheSavedUSD*10000) / 10000,
			"total_tokens":       b.TotalTokens,
			"cost_usd":           math.Round(b.CostUSD*10000) / 10000,
			"turns_count":        b.TurnsCount,
		})
	}
	sort.Slice(byModel, func(i, j int) bool {
		cI, _ := byModel[i]["cost_usd"].(float64)
		cJ, _ := byModel[j]["cost_usd"].(float64)
		if cI != cJ {
			return cI > cJ
		}
		tI, _ := byModel[i]["total_tokens"].(int)
		tJ, _ := byModel[j]["total_tokens"].(int)
		return tI > tJ
	})

	var sb strings.Builder
	sb.WriteString("# Token and Cost Usage Report\n\n")
	sb.WriteString("| Scope | Turns | Input Tokens | Output Tokens | Total Tokens | Est. Cost (USD) |\n")
	sb.WriteString("|---|---|---|---|---|---|\n")
	sb.WriteString(fmt.Sprintf("| Active Session | %d | %s | %s | %s | $%.4f |\n",
		sessionBucket.TurnsCount, formatNumber(sessionBucket.InputTokens), formatNumber(sessionBucket.OutputTokens), formatNumber(sessionBucket.TotalTokens), sessionBucket.CostUSD))
	sb.WriteString(fmt.Sprintf("| Today | %d | %s | %s | %s | $%.4f |\n",
		dayBucket.TurnsCount, formatNumber(dayBucket.InputTokens), formatNumber(dayBucket.OutputTokens), formatNumber(dayBucket.TotalTokens), dayBucket.CostUSD))
	sb.WriteString(fmt.Sprintf("| Last 7 Days | %d | %s | %s | %s | $%.4f |\n",
		weekBucket.TurnsCount, formatNumber(weekBucket.InputTokens), formatNumber(weekBucket.OutputTokens), formatNumber(weekBucket.TotalTokens), weekBucket.CostUSD))
	sb.WriteString(fmt.Sprintf("| Last 30 Days | %d | %s | %s | %s | $%.4f |\n",
		monthBucket.TurnsCount, formatNumber(monthBucket.InputTokens), formatNumber(monthBucket.OutputTokens), formatNumber(monthBucket.TotalTokens), monthBucket.CostUSD))
	sb.WriteString(fmt.Sprintf("| Past Year | %d | %s | %s | %s | $%.4f |\n",
		yearBucket.TurnsCount, formatNumber(yearBucket.InputTokens), formatNumber(yearBucket.OutputTokens), formatNumber(yearBucket.TotalTokens), yearBucket.CostUSD))
	sb.WriteString(fmt.Sprintf("| All Time | %d | %s | %s | %s | $%.4f |\n",
		allTimeBucket.TurnsCount, formatNumber(allTimeBucket.InputTokens), formatNumber(allTimeBucket.OutputTokens), formatNumber(allTimeBucket.TotalTokens), allTimeBucket.CostUSD))

	if len(byModel) > 0 {
		sb.WriteString("\n### Breakdown by Model\n")
		sb.WriteString("| Model | Provider | Turns | Total Tokens | Est. Cost (USD) |\n")
		sb.WriteString("|---|---|---|---|---|\n")
		for _, m := range byModel {
			sb.WriteString(fmt.Sprintf("| `%s` | %s | %d | %s | $%.4f |\n",
				m["model"], m["provider"], m["turns_count"], formatNumber(m["total_tokens"].(int)), m["cost_usd"].(float64)))
		}
	}

	limitRecent := 60
	if len(records) < limitRecent {
		limitRecent = len(records)
	}
	recent := make([]map[string]any, 0, limitRecent)
	for i := len(records) - 1; i >= 0 && len(recent) < limitRecent; i-- {
		r := records[i]
		recent = append(recent, map[string]any{
			"id":            r.ID,
			"timestamp":     r.Timestamp,
			"conv_id":       r.ConvID,
			"conv_title":    convTitleByID[r.ConvID],
			"model":         r.Model,
			"provider":      r.Provider,
			"input_tokens":  r.InputTokens,
			"output_tokens": r.OutputTokens,
			"total_tokens":  r.TotalTokens,
			"cost_usd":      math.Round(r.CostUSD*10000) / 10000,
		})
	}

	return map[string]any{
		"session":  sessionBucket.toMap(),
		"day":      dayBucket.toMap(),
		"week":     weekBucket.toMap(),
		"month":    monthBucket.toMap(),
		"year":     yearBucket.toMap(),
		"all_time": allTimeBucket.toMap(),
		"periods": map[string]any{
			"session":  sessionBucket.toMap(),
			"today":    dayBucket.toMap(),
			"day":      dayBucket.toMap(),
			"week":     weekBucket.toMap(),
			"month":    monthBucket.toMap(),
			"year":     yearBucket.toMap(),
			"all_time": allTimeBucket.toMap(),
		},
		"by_model":        byModel,
		"models":          byModel,
		"recent":          recent,
		"ledger_path":     usageLedgerFilePath(),
		"markdown_report": sb.String(),
	}
}

// ClearUsageLedger removes all recorded token usage entries from disk.
func (hm *HarnessManager) ClearUsageLedger() error {
	usageLedgerMu.Lock()
	defer usageLedgerMu.Unlock()
	return saveUsageLedgerLocked(make([]UsageRecord, 0))
}

func formatNumber(n int) string {
	if n < 1000 {
		return fmt.Sprintf("%d", n)
	}
	str := fmt.Sprintf("%d", n)
	var res []string
	for len(str) > 3 {
		res = append([]string{str[len(str)-3:]}, res...)
		str = str[:len(str)-3]
	}
	if len(str) > 0 {
		res = append([]string{str}, res...)
	}
	return strings.Join(res, ",")
}

func getInt64(val any) int64 {
	switch v := val.(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	case string:
		var n int64
		_, _ = fmt.Sscanf(v, "%d", &n)
		return n
	default:
		return 0
	}
}

func getInt(m map[string]any, keys ...string) int {
	for _, k := range keys {
		if val, ok := m[k]; ok {
			switch v := val.(type) {
			case int:
				return v
			case int64:
				return int(v)
			case float64:
				return int(v)
			case string:
				var n int
				_, _ = fmt.Sscanf(v, "%d", &n)
				return n
			}
		}
	}
	return 0
}
