package nintendovideo

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"wwfc/logging"
)

// The episode library, rotation state and on-disk BOSS cache, laid out under one data directory:
//
//	content/{prefix}/slot{N}/{prefix}{N}.{date}.{a}.{b}.moflex   raw MOFLEX video
//	content/{prefix}/titles.txt                                   "{stem}.boss: Title"
//	assets/{thumbnail,banner}.jpg, assets/{thumbs,banners}/{stem}.jpg
//	state.json                                                    current episode per task
//	cache/{task}.{since}.boss                                     encrypted container served

// regionPrefixes lists the task prefixes with the title id each belongs to, in the order the policylist groups them.
var regionPrefixes = []struct {
	prefix  string
	titleID uint64
}{
	{"ESE_MD", 0x000400000004AA00}, // USA
	{"ESP_MD", 0x000400000004AB00}, // Europe
	{"EWP_MD", 0x000400000004AB00}, // Europe (English/PAL-wide)
	{"ESJ_MD", 0x000400000004A900}, // Japan
}

const slotsPerRegion = 4

const (
	rotateEvery  = 7 * 24 * time.Hour
	expiresAfter = 7 * 24 * time.Hour // the NVSP header is stamped when a task rotates onto an episode
)

var nameRe = regexp.MustCompile(`^([A-Z]{3}_MD)(\d)\.(\d{4}-\d{2}-\d{2})\.(\d+)\.(\d+)$`)

// allTasks are every task id, region by region.
func allTasks() []string {
	var tasks []string
	for _, r := range regionPrefixes {
		for s := 1; s <= slotsPerRegion; s++ {
			tasks = append(tasks, r.prefix+strconv.Itoa(s))
		}
	}
	return tasks
}

func regionIndex(prefix string) int {
	for i, r := range regionPrefixes {
		if r.prefix == prefix {
			return i
		}
	}
	return -1
}

type episode struct {
	path   string
	prefix string
	slot   int
	date   string
	title  string
}

func (e episode) name() string { return filepath.Base(e.path) }
func (e episode) stem() string { return strings.TrimSuffix(e.name(), ".moflex") }

type stateEntry struct {
	File  string `json:"file"`
	Since int64  `json:"since"`
}

// Library is the Nintendo Video content under one data directory.
type Library struct {
	root string
	key  []byte
	mu   sync.Mutex
	now  func() time.Time
}

// NewLibrary opens the library at root, encrypting containers with the BOSS key in keyFile (or the environment).
func NewLibrary(root, keyFile string) (*Library, error) {
	key, err := loadBossKey(keyFile)
	if err != nil {
		return nil, err
	}
	return &Library{root: root, key: key, now: time.Now}, nil
}

func (l *Library) content() string   { return filepath.Join(l.root, "content") }
func (l *Library) cacheDir() string  { return filepath.Join(l.root, "cache") }
func (l *Library) assetsDir() string { return filepath.Join(l.root, "assets") }
func (l *Library) stateFile() string { return filepath.Join(l.root, "state.json") }

func (l *Library) loadTitles(prefix string) map[string]string {
	titles := map[string]string{}
	data, err := os.ReadFile(filepath.Join(l.content(), prefix, "titles.txt"))
	if err != nil {
		return titles
	}
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		key, title, ok := strings.Cut(line, ": ")
		if ok {
			titles[strings.TrimSpace(strings.TrimSuffix(key, ".boss"))] = strings.TrimSpace(title)
		}
	}
	return titles
}

// episodes lists a task's episodes, oldest first, with re-uploads of the same video collapsed.
func (l *Library) episodes(task string) []episode {
	prefix := task[:len(task)-1]
	slot, _ := strconv.Atoi(task[len(task)-1:])
	dir := filepath.Join(l.content(), prefix, "slot"+strconv.Itoa(slot))
	titles := l.loadTitles(prefix)

	paths, _ := filepath.Glob(filepath.Join(dir, "*.moflex"))
	sort.Strings(paths)

	type seenKey struct {
		title string
		size  int64
	}
	seen := map[seenKey]bool{}
	var eps []episode
	for _, p := range paths {
		stem := strings.TrimSuffix(filepath.Base(p), ".moflex")
		m := nameRe.FindStringSubmatch(stem)
		if m == nil {
			continue
		}
		title := titles[stem]
		info, err := os.Stat(p)
		if err != nil {
			continue
		}
		key := seenKey{title, info.Size()}
		if title != "" && seen[key] {
			continue
		}
		seen[key] = true
		eps = append(eps, episode{path: p, prefix: prefix, slot: slot, date: m[3], title: title})
	}
	return eps
}

func (l *Library) loadState() map[string]stateEntry {
	state := map[string]stateEntry{}
	if data, err := os.ReadFile(l.stateFile()); err == nil {
		if json.Unmarshal(data, &state) != nil || state == nil {
			state = map[string]stateEntry{}
		}
	}
	return state
}

func (l *Library) saveState(state map[string]stateEntry) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(state); err != nil {
		return err
	}
	return writeFileAtomic(l.stateFile(), buf.Bytes())
}

func writeFileAtomic(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Chmod(0o644); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func (l *Library) current(state map[string]stateEntry, task string) *episode {
	entry, ok := state[task]
	if !ok {
		return nil
	}
	for _, e := range l.episodes(task) {
		if e.name() == entry.File {
			return &e
		}
	}
	return nil
}

func (l *Library) setEpisode(state map[string]stateEntry, task string, ep episode, now int64) {
	state[task] = stateEntry{File: ep.name(), Since: now}
	title := ep.title
	if title == "" {
		title = "untitled"
	}
	logging.Info("NV", task, "->", ep.name(), "("+title+")")
}

// advance moves a task to the next-newer episode, wrapping to the oldest.
func (l *Library) advance(state map[string]stateEntry, task string, now int64) bool {
	eps := l.episodes(task)
	if len(eps) == 0 {
		return false
	}
	idx := 0
	cur := state[task].File
	for i, e := range eps {
		if e.name() == cur {
			idx = (i + 1) % len(eps)
			break
		}
	}
	l.setEpisode(state, task, eps[idx], now)
	return true
}

// Tick initialises empty tasks and rotates stale ones. It reports whether anything changed.
func (l *Library) Tick() (bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now().Unix()
	state := l.loadState()
	changed := false
	for _, task := range allTasks() {
		entry, ok := state[task]
		switch {
		case !ok || l.current(state, task) == nil:
			changed = l.advance(state, task, now) || changed
		case now-entry.Since >= int64(rotateEvery/time.Second):
			changed = l.advance(state, task, now) || changed
		}
	}
	if changed {
		if err := l.saveState(state); err != nil {
			return false, err
		}
		l.pruneCache(state)
	}
	return changed, nil
}

func (l *Library) buildPayload(ep episode, since int64) ([]byte, error) {
	pick := func(sub, fallback string) ([]byte, error) {
		if data, err := os.ReadFile(filepath.Join(l.assetsDir(), sub, ep.stem()+".jpg")); err == nil {
			return data, nil // the episode's own keyframe
		}
		return os.ReadFile(filepath.Join(l.assetsDir(), fallback))
	}
	thumb, err := pick("thumbs", "thumbnail.jpg")
	if err != nil {
		return nil, err
	}
	bannerImg, err := pick("banners", "banner.jpg")
	if err != nil {
		return nil, err
	}
	video, err := os.ReadFile(ep.path)
	if err != nil {
		return nil, err
	}

	rel := time.Unix(since, 0).UTC()
	vid := ep.prefix[:3] + strconv.Itoa(ep.slot) + strings.ReplaceAll(ep.date, "-", "")
	title := ep.title
	if title == "" {
		title = "Nintendo Video " + ep.date
	}
	return buildPayload(payload{
		videoID:     "MD" + vid,
		title:       title,
		description: title + "\nOriginally released " + ep.date + ".",
		release:     rel,
		expiration:  rel.Add(expiresAfter),
		video:       video,
		thumbnail:   thumb,
		banners:     []banner{newBanner("ID"+vid, bannerImg)},
	}), nil
}

// ContainerFor returns the path of the encrypted container currently served for task, building it if needed. It
// returns an empty path when the task has no content.
func (l *Library) ContainerFor(task string) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	state := l.loadState()
	ep := l.current(state, task)
	if ep == nil {
		return "", nil
	}
	since := state[task].Since
	out := filepath.Join(l.cacheDir(), fmt.Sprintf("%s.%d.boss", task, since))
	if _, err := os.Stat(out); err == nil {
		return out, nil
	}
	if err := os.MkdirAll(l.cacheDir(), 0o755); err != nil {
		return "", err
	}
	pl, err := l.buildPayload(*ep, since)
	if err != nil {
		return "", err
	}
	stamp, _ := strconv.ParseUint(time.Unix(since, 0).UTC().Format("2006010215"), 10, 32)
	version := uint32(stamp) + uint32(regionIndex(ep.prefix)*slotsPerRegion+(ep.slot-1))
	data, err := bossEncrypt(l.key, pl, regionPrefixes[regionIndex(ep.prefix)].titleID, uint32(ep.slot), version, uint64(since), datatypeNV)
	if err != nil {
		return "", err
	}
	if err := writeFileAtomic(out, data); err != nil {
		return "", err
	}
	logging.Info("NV", "built", filepath.Base(out), "from", ep.name())
	return out, nil
}

func (l *Library) pruneCache(state map[string]stateEntry) {
	keep := map[string]bool{}
	for task, v := range state {
		keep[fmt.Sprintf("%s.%d.boss", task, v.Since)] = true
	}
	entries, _ := os.ReadDir(l.cacheDir())
	for _, e := range entries {
		if !keep[e.Name()] {
			_ = os.Remove(filepath.Join(l.cacheDir(), e.Name()))
		}
	}
}

// Status describes what each task is serving, one line per task.
func (l *Library) Status() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	state := l.loadState()
	var lines []string
	for _, task := range allTasks() {
		eps := l.episodes(task)
		line := fmt.Sprintf("%s: %3d eps  since -  (none)", task, len(eps))
		if ep := l.current(state, task); ep != nil {
			since := time.Unix(state[task].Since, 0).UTC().Format("2006-01-02 15:04")
			line = fmt.Sprintf("%s: %3d eps  since %s  %s  %s", task, len(eps), since, ep.name(), ep.title)
		}
		lines = append(lines, line)
	}
	return lines
}

// Rotate advances one task, or all of them when task is empty, to the next episode now.
func (l *Library) Rotate(task string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	tasks := allTasks()
	if task != "" {
		tasks = []string{task}
	}
	state := l.loadState()
	now := l.now().Unix()
	for _, t := range tasks {
		l.advance(state, t, now)
	}
	if err := l.saveState(state); err != nil {
		return err
	}
	l.pruneCache(state)
	return nil
}

// Set pins a task to a specific .moflex file name.
func (l *Library) Set(task, file string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, ep := range l.episodes(task) {
		if ep.name() == file {
			state := l.loadState()
			l.setEpisode(state, task, ep, l.now().Unix())
			if err := l.saveState(state); err != nil {
				return err
			}
			l.pruneCache(state)
			return nil
		}
	}
	return errors.New("no such episode for " + task + ": " + file)
}

// Verify decrypts and parses the container being served for task and describes it.
func (l *Library) Verify(task string) (string, error) {
	path, err := l.ContainerFor(task)
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", errors.New("no content for " + task)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	inner, err := bossPayload(l.key, data)
	if err != nil {
		return "", err
	}
	p, err := parsePayload(inner)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(inner)
	return fmt.Sprintf("%s: %s %q, release %s, expires %s, video %d bytes, thumbnail %d bytes, %d banner(s), payload sha256 %x",
		task, p.videoID, p.title, p.release.Format(time.RFC3339), p.expiration.Format(time.RFC3339),
		len(p.video), len(p.thumbnail), len(p.banners), sum), nil
}
