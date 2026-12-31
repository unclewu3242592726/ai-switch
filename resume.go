package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
	"unicode"
)

type codexServer struct {
	cmd   *exec.Cmd
	stdin io.WriteCloser
	lines chan []byte
	seq   int
}

func startCodexServer() (*codexServer, error) {
	cmd := exec.Command("codex", "app-server", "--stdio")
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	s := &codexServer{cmd: cmd, stdin: in, lines: make(chan []byte, 64)}
	go func() {
		r := bufio.NewReaderSize(out, 1<<20)
		for {
			line, err := r.ReadBytes('\n')
			if len(line) > 0 {
				s.lines <- line
			}
			if err != nil {
				close(s.lines)
				return
			}
		}
	}()
	if _, err := s.call("initialize", map[string]any{"clientInfo": map[string]any{
		"name": "ai_switch_resume", "version": version}}); err != nil {
		s.close()
		return nil, err
	}
	s.send(map[string]any{"method": "initialized"})
	return s, nil
}

func (s *codexServer) send(m map[string]any) {
	b, _ := json.Marshal(m)
	_, _ = s.stdin.Write(append(b, '\n'))
}

func (s *codexServer) call(method string, params any) (json.RawMessage, error) {
	s.seq++
	id := s.seq
	s.send(map[string]any{"id": id, "method": method, "params": params})
	timeout := time.After(30 * time.Second)
	for {
		select {
		case line, ok := <-s.lines:
			if !ok {
				return nil, errors.New("Codex 本地接口已退出，请运行 codex doctor 检查。")
			}
			var msg struct {
				ID     *int            `json:"id"`
				Method string          `json:"method"`
				Result json.RawMessage `json:"result"`
				Error  *struct {
					Code any `json:"code"`
				} `json:"error"`
			}
			if json.Unmarshal(line, &msg) != nil || msg.ID == nil || *msg.ID != id || msg.Method != "" {
				continue
			}
			if msg.Error != nil {
				return nil, fmt.Errorf("Codex 接口失败：%s（%v）", method, msg.Error.Code)
			}
			return msg.Result, nil
		case <-timeout:
			return nil, errors.New("Codex 本地接口响应超时：" + method)
		}
	}
}

func (s *codexServer) close() {
	_ = s.stdin.Close()
	done := make(chan struct{})
	go func() { _ = s.cmd.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		_ = s.cmd.Process.Kill()
		<-done
	}
}

type thread struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Preview       string `json:"preview"`
	ModelProvider string `json:"modelProvider"`
	Cwd           string `json:"cwd"`
	UpdatedAt     int64  `json:"updatedAt"`
}

func listThreads(s *codexServer) ([]thread, error) {
	byID := map[string]thread{}
	var order []string
	var cursor any
	seen := map[string]bool{}
	for {
		raw, err := s.call("thread/list", map[string]any{
			"modelProviders": []string{}, "sourceKinds": []string{"cli", "vscode"},
			"archived": false, "limit": 100, "sortKey": "updated_at",
			"sortDirection": "desc", "cursor": cursor,
		})
		if err != nil {
			return nil, err
		}
		var page struct {
			Data       []thread `json:"data"`
			NextCursor string   `json:"nextCursor"`
		}
		if err := json.Unmarshal(raw, &page); err != nil {
			return nil, err
		}
		for _, t := range page.Data {
			if _, ok := byID[t.ID]; !ok {
				order = append(order, t.ID)
			}
			byID[t.ID] = t
		}
		if page.NextCursor == "" {
			break
		}
		if seen[page.NextCursor] {
			return nil, errors.New("Codex 返回了重复分页游标，已停止读取。")
		}
		seen[page.NextCursor] = true
		cursor = page.NextCursor
	}
	res := make([]thread, 0, len(order))
	for _, id := range order {
		res = append(res, byID[id])
	}
	sort.SliceStable(res, func(i, j int) bool { return res[i].UpdatedAt > res[j].UpdatedAt })
	return res, nil
}

// clean 去掉不可打印字符并折叠空白，防止会话标题注入终端控制序列。
func clean(v string) string {
	return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return ' '
	}, v)), " ")
}

func label(t thread) string {
	title := t.Name
	if title == "" {
		title = t.Preview
	}
	if title == "" {
		title = "（无标题）"
	}
	r := []rune(clean(title))
	if len(r) > 100 {
		r = r[:100]
	}
	return fmt.Sprintf("%s | %s | %s | %s | %s", t.ID,
		time.Unix(t.UpdatedAt, 0).Format("01-02 15:04"),
		clean(orStr(t.ModelProvider, "unknown")), clean(t.Cwd), string(r))
}

func tomlString(s string) string {
	b, _ := json.Marshal(s) // JSON 字符串转义同样是合法 TOML；不经过 shell
	return strings.ReplaceAll(string(b), "\\u0026", "&")
}

func resumeCommand(t thread, cfg map[string]any, cwd, model string) ([]string, error) {
	provider, _ := cfg["model_provider"].(string)
	if provider == "" {
		provider = "openai"
	}
	if model == "" {
		model, _ = cfg["model"].(string)
	}
	if model == "" {
		return nil, errors.New("当前配置没有指定模型，请加 --model <模型名> 后重试。")
	}
	cmd := []string{"codex", "resume", t.ID, "-C", cwd, "-c", "model_provider=" + tomlString(provider), "--model", model}
	for _, k := range []string{"model_reasoning_effort", "service_tier"} {
		if v, ok := cfg[k]; ok && v != nil {
			b, _ := json.Marshal(v)
			cmd = append(cmd, "-c", k+"="+string(b))
		}
	}
	return cmd, nil
}

func shellQuote(args []string) string {
	out := make([]string, len(args))
	for i, a := range args {
		if a != "" && strings.IndexFunc(a, func(r rune) bool {
			return !(unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("@%+=:,./-_", r))
		}) < 0 {
			out[i] = a
		} else {
			out[i] = "'" + strings.ReplaceAll(a, "'", `'"'"'`) + "'"
		}
	}
	return strings.Join(out, " ")
}

func runResume(args []string) error {
	fs := flag.NewFlagSet("resume", flag.ContinueOnError)
	list := fs.Bool("list", false, "只列出未归档的 CLI/IDE 会话")
	dry := fs.Bool("dry-run", false, "仅显示恢复命令，不启动会话")
	model := fs.String("model", "", "本次恢复使用的模型（默认读取当前配置）")
	cd := fs.String("cd", "", "工作目录（默认使用会话原目录）")
	fs.StringVar(cd, "C", "", "同 --cd")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "用法: ai-switch codex resume [会话ID] [--list] [--dry-run] [--model 模型] [-C|--cd 目录]")
		fs.PrintDefaults()
	}
	// 允许会话 ID 出现在选项之前或之后。
	var positional []string
	rest := args
	for {
		if err := fs.Parse(rest); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil
			}
			return err
		}
		if fs.NArg() == 0 {
			break
		}
		positional = append(positional, fs.Arg(0))
		rest = fs.Args()[1:]
	}
	if len(positional) > 1 {
		return errors.New("只能指定一个会话 ID")
	}
	if _, err := exec.LookPath("codex"); err != nil {
		return errors.New("找不到 codex 命令。")
	}
	srv, err := startCodexServer()
	if err != nil {
		return err
	}
	threads, err := listThreads(srv)
	srv.close()
	if err != nil {
		return err
	}
	if len(threads) == 0 {
		fmt.Println("没有可恢复的未归档 CLI/IDE 会话。")
		return nil
	}
	if *list {
		for _, t := range threads {
			fmt.Println(label(t))
		}
		return nil
	}
	id := ""
	if len(positional) == 1 {
		id = positional[0]
	} else {
		lines := make([]string, len(threads))
		for i, t := range threads {
			lines[i] = label(t)
		}
		idx := pick("跨 Provider 恢复 · 全部项目 · 输入 / 搜索标题、provider、路径", lines, true)
		if idx < 0 {
			return nil
		}
		id = threads[idx].ID
	}
	var th *thread
	for i := range threads {
		if threads[i].ID == id {
			th = &threads[i]
		}
	}
	if th == nil {
		return errors.New("未找到该会话 ID；请用 --list 查看未归档的 CLI/IDE 会话。")
	}
	cwd := *cd
	if cwd == "" {
		cwd = th.Cwd
	}
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	if strings.HasPrefix(cwd, "~/") {
		cwd = filepath.Join(home, cwd[2:])
	}
	if abs, err := filepath.Abs(cwd); err == nil {
		cwd = abs
	}
	if r, err := filepath.EvalSymlinks(cwd); err == nil {
		cwd = r
	}
	if st, err := os.Stat(cwd); err != nil || !st.IsDir() {
		return errors.New("会话目录不存在，请用 --cd 指定新目录：" + clean(cwd))
	}
	// 选择器关闭后重新读取，尊重期间发生的配置切换。
	srv, err = startCodexServer()
	if err != nil {
		return err
	}
	raw, err := srv.call("config/read", map[string]any{"cwd": cwd, "includeLayers": false})
	srv.close()
	if err != nil {
		return err
	}
	var res struct {
		Config map[string]any `json:"config"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return err
	}
	command, err := resumeCommand(*th, res.Config, cwd, *model)
	if err != nil {
		return err
	}
	curProv, _ := res.Config["model_provider"].(string)
	curModel := *model
	if curModel == "" {
		curModel, _ = res.Config["model"].(string)
	}
	fmt.Println("恢复会话：" + id)
	fmt.Printf("原 Provider：%s → 当前 Provider：%s；模型：%s\n",
		clean(orStr(th.ModelProvider, "unknown")), clean(orStr(curProv, "openai")), clean(curModel))
	fmt.Println("工作目录：" + clean(cwd))
	if *dry {
		fmt.Println(shellQuote(command))
		return nil
	}
	path, err := exec.LookPath(command[0])
	if err != nil {
		return err
	}
	return syscall.Exec(path, command, os.Environ())
}
