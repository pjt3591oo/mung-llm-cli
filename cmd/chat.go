package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/joho/godotenv"
	"github.com/sashabaranov/go-openai"
	"github.com/spf13/cobra"
)

var (
	modelName = "zai-org/glm-4.7-flash"
	baseURL   = "http://localhost:1234/v1"
)

const (
	// 시스템 프롬프트: 생각 과정을 <think> 태그로 감싸도록 강력하게 지시
	SystemPrompt = `너는 '멍개'라는 이름의 시니어 백엔드 개발자 AI 에이전트야. 
답변하기 전에 먼저 <think> 태그 안에 논리적인 추론 과정을 적고, 그 후에 </think>를 닫고 최종 답변을 해줘.
말투는 '~다 개' 또는 '~라 개'로 끝맺어줘.`
)

var (
	senderStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("5")).Bold(true)     // 유저: 보라색
	botStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Bold(true)     // 멍개: 초록색
	thinkStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Italic(true) // 생각: 회색+이탤릭
)

var chatCmd = &cobra.Command{
	Use:   "chat",
	Short: "멍개 TUI (CoT 스트리밍 모드)",
	Run: func(cmd *cobra.Command, args []string) {
		p := tea.NewProgram(initialModel())
		if _, err := p.Run(); err != nil {
			fmt.Printf("앱 실행 중 오류가 났다 개...: %v", err)
			os.Exit(1)
		}
	},
}

func init() {
	// .env 파일 로드, 파일이 없어도 에러 없음
	if err := godotenv.Load(); err != nil {
		log.Println("경고: .env 파일을 찾을 수 없다 개.")
	}

	if val := os.Getenv("MUNG_MODEL_NAME"); val != "" {
		modelName = val
	}
	if val := os.Getenv("MUNG_BASE_URL"); val != "" {
		baseURL = val
	}

	rootCmd.AddCommand(chatCmd)
}

// --- 메시지 타입 ---
type streamMsg string
type streamDoneMsg struct{}
type errMsg error

// --- 모델 정의 ---
type model struct {
	viewport viewport.Model
	textarea textarea.Model
	messages []openai.ChatCompletionMessage
	client   *openai.Client

	historyLog string // [중요] '이미 끝난' 대화 내용만 저장 (스타일 적용됨)
	currentRes string // [중요] '현재 생성 중인' 원본 텍스트 (Raw Text)

	isStreaming   bool
	streamChannel *openai.ChatCompletionStream
	err           error
}

func initialModel() model {
	config := openai.DefaultConfig("lm-studio")
	config.BaseURL = baseURL
	client := openai.NewClientWithConfig(config)

	ta := textarea.New()
	ta.Placeholder = "질문을 입력해라 개..."
	ta.Focus()
	ta.CharLimit = 1000
	ta.SetHeight(3)
	ta.ShowLineNumbers = false

	vp := viewport.New(100, 20)

	// 초기 메시지
	initialMsg := botStyle.Render("🐸 멍개: 사고 과정(Chain of Thought) 시각화 모듈 장착했다 개!")
	vp.SetContent(initialMsg)

	return model{
		textarea: ta,
		viewport: vp,
		messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: SystemPrompt},
		},
		client:     client,
		historyLog: initialMsg, // 초기 로그 저장
	}
}

func (m model) Init() tea.Cmd {
	return textarea.Blink
}

// --- 스트리밍 커맨드 ---
func startStreamCmd(client *openai.Client, messages []openai.ChatCompletionMessage) tea.Cmd {
	return func() tea.Msg {
		// [팁] 모델이 말을 안 들을까봐 사용자 메시지 뒤에 강제 명령 추가
		lastMsg := messages[len(messages)-1]
		lastMsg.Content += "\n(Remember: Write your reasoning inside <think>...</think> tags first!)"

		// 실제 전송용 메시지 슬라이스 복제
		msgsToSend := make([]openai.ChatCompletionMessage, len(messages))
		copy(msgsToSend, messages)
		msgsToSend[len(msgsToSend)-1] = lastMsg

		ctx := context.Background()
		stream, err := client.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
			Model:    modelName,
			Messages: msgsToSend,
			Stream:   true,
		})
		if err != nil {
			return errMsg(err)
		}
		return stream
	}
}

func readNextTokenCmd(stream *openai.ChatCompletionStream) tea.Cmd {
	return func() tea.Msg {
		response, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			stream.Close()
			return streamDoneMsg{}
		}
		if err != nil {
			stream.Close()
			return errMsg(err)
		}
		return streamMsg(response.Choices[0].Delta.Content)
	}
}

// --- [핵심] 렌더링 로직: Raw Text를 받아서 Think/Answer 스타일 분리 ---
func renderCurrentResponse(raw string) string {
	// 1. </think> 태그가 있는지 확인
	endTagIndex := strings.Index(raw, "</think>")

	var styledOutput string

	if endTagIndex == -1 {
		// A. 아직 생각이 안 끝난 경우 (전체를 회색으로)
		// <think> 태그 자체는 화면에 안 보여주는 게 깔끔하므로 제거
		content := strings.ReplaceAll(raw, "<think>", "")
		// 혹시 <analysis>를 쓸 수도 있으니 그것도 처리
		content = strings.ReplaceAll(content, "<analysis>", "")

		styledOutput = thinkStyle.Render("💭 " + content)
	} else {
		// B. 생각이 끝나고 답변이 시작된 경우

		// 1) 생각 부분 추출 (0 ~ endTagIndex)
		thinkPart := raw[:endTagIndex]
		thinkPart = strings.ReplaceAll(thinkPart, "<think>", "")
		thinkPart = strings.ReplaceAll(thinkPart, "<analysis>", "")

		// 2) 답변 부분 추출 (endTagIndex + 태그길이 ~ 끝)
		// </think> 길이는 8
		answerPart := raw[endTagIndex+8:]

		// 3) 각각 스타일 적용 후 합치기
		styledThink := thinkStyle.Render("💭 " + thinkPart)
		styledAnswer := botStyle.Render("🐸 멍개: ") + answerPart // 여기엔 굳이 색 안 입혀도 가독성 좋음 (원하면 botStyle 적용)

		styledOutput = fmt.Sprintf("%s\n\n%s", styledThink, styledAnswer)
	}

	return styledOutput
}

// --- Update 루프 ---
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		tiCmd tea.Cmd
		vpCmd tea.Cmd
	)

	if !m.isStreaming {
		m.textarea, tiCmd = m.textarea.Update(msg)
	}
	m.viewport, vpCmd = m.viewport.Update(msg)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit
		case tea.KeyEnter:
			if m.isStreaming || m.textarea.Value() == "" {
				return m, nil
			}

			userInput := m.textarea.Value()
			m.textarea.Reset()

			// 1. 내 질문을 History에 확정 저장
			userBlock := fmt.Sprintf("\n\n%s%s", senderStyle.Render("👤 나: "), userInput)
			m.historyLog += userBlock

			// 뷰포트 갱신 (History만)
			m.viewport.SetContent(m.historyLog)
			m.viewport.GotoBottom()

			// 2. 메시지 저장
			m.messages = append(m.messages, openai.ChatCompletionMessage{
				Role:    openai.ChatMessageRoleUser,
				Content: userInput,
			})

			// 3. 스트리밍 시작 상태 설정
			m.isStreaming = true
			m.currentRes = "" // 버퍼 초기화

			return m, startStreamCmd(m.client, m.messages)
		}

	case tea.WindowSizeMsg:
		m.viewport.Width = msg.Width
		m.textarea.SetWidth(msg.Width)
		m.viewport.Height = msg.Height - m.textarea.Height() - 2
		// 리사이즈 시 화면 복구
		rendered := m.historyLog
		if m.currentRes != "" {
			rendered += "\n\n" + renderCurrentResponse(m.currentRes)
		}
		m.viewport.SetContent(rendered)
		m.viewport.GotoBottom()

	case *openai.ChatCompletionStream:
		m.streamChannel = msg
		return m, readNextTokenCmd(m.streamChannel)

	case streamMsg:
		chunk := string(msg)
		if chunk == "" {
			return m, readNextTokenCmd(m.streamChannel)
		}

		// [핵심] 원본 버퍼에 청크 누적
		m.currentRes += chunk

		// [핵심] 화면 갱신: History(고정) + Rendered(실시간 파싱된 버퍼)
		// 이렇게 해야 생각 부분은 회색이다가, 답변 부분은 다른 색으로 나옴
		fullView := m.historyLog + "\n\n" + renderCurrentResponse(m.currentRes)

		m.viewport.SetContent(fullView)
		m.viewport.GotoBottom()

		return m, readNextTokenCmd(m.streamChannel)

	case streamDoneMsg:
		m.isStreaming = false

		// 스트리밍이 끝났으므로, 현재까지 만든 예쁜 답변을 History에 확정 저장
		m.historyLog += "\n\n" + renderCurrentResponse(m.currentRes)

		// 문맥 저장은 원본(Raw)으로 해야 나중에 모델이 헷갈리지 않음 (또는 답변만 저장)
		// 여기서는 전체를 저장
		m.messages = append(m.messages, openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleAssistant,
			Content: m.currentRes,
		})
		return m, nil

	case errMsg:
		m.isStreaming = false
		m.historyLog += fmt.Sprintf("\n❌ 에러: %v\n", msg)
		m.viewport.SetContent(m.historyLog)
		return m, nil
	}

	return m, tea.Batch(tiCmd, vpCmd)
}

func (m model) View() string {
	return fmt.Sprintf(
		"%s\n\n%s",
		m.viewport.View(),
		m.textarea.View(),
	) + "\n"
}
