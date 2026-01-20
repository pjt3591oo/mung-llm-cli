# 🐸 멍개 CLI (mung-llm-CLI)

> **"터미널을 떠나지 마라 개! 내가 다 도와준다 개!"**
> 내 로컬 머신에서 돌아가는, 개인정보 걱정 없고 API 비용도 0원인 나만의 AI 에이전트.

*(👆 위에서 생성한 썸네일 이미지를 프로젝트 폴더에 넣고 경로를 맞춰주세요)*

## 📖 소개 (Introduction)

**멍개 CLI**는 Go 언어로 개발된 터미널 기반의 AI 에이전트입니다.

개발 작업을 하다가 웹 브라우저를 켜고 ChatGPT에 접속해서 질문하고 다시 돌아오는 과정이 귀찮으셨나요? 혹은 내 소중한 코드를 외부 서버로 전송하는 것이 찝찝하셨나요?

멍개 CLI는 **LM Studio**와 연동하여 로컬 컴퓨터에 있는 LLM 모델을 사용합니다. 인터넷이 끊겨도, 지갑 사정이 여의치 않아도(?) 언제나 당신 곁에서 코딩을 도와줍니다.

## ✨ 주요 특징 (Features)

* **🚀 Go 언어 기반:** 빠르고 가벼우며, 단일 바이너리로 배포가 쉽습니다.
* **🔒 100% 로컬 & 프라이빗:** 모든 데이터는 당신의 컴퓨터 안에서만 처리됩니다. API 비용 걱정이 없습니다.
* **🖥️ 세련된 TUI (Text User Interface):** `Bubble Tea`를 활용하여, 터미널에서도 입력창과 출력창이 분리된 깔끔한 UX를 제공합니다.
* **🌊 실시간 스트리밍:** 답변이 완성될 때까지 기다릴 필요 없이, 타자 치듯 실시간으로 생성되는 답변을 볼 수 있습니다.
* **🧠 사고 과정(CoT) 시각화:** AI가 답변을 내놓기 전에 생각하는 과정(Chain of Thought)을 회색 이탤릭체로 분리하여 보여줍니다. AI의 추론 과정을 엿볼 수 있습니다.

## 🛠️ 기술 스택 (Tech Stack)

* [Go (Golang)](https://go.dev/)
* [Cobra](https://github.com/spf13/cobra) - 강력한 CLI 프레임워크
* [Bubble Tea](https://github.com/charmbracelet/bubbletea) - 터미널 UI 라이브러리 (The Elm Architecture)
* [Lipgloss](https://github.com/charmbracelet/lipgloss) - 터미널 스타일링 도구
* [go-openai](https://github.com/sashabaranov/go-openai) - OpenAI API 클라이언트 (로컬 서버 연동용)

## ⚙️ 시작하기 (Getting Started)

### 1. 필수 요구사항 (Prerequisites)

이 프로젝트를 실행하려면 다음이 설치되어 있어야 합니다.

* **Go** (1.20 버전 이상 권장)
* **[LM Studio](https://lmstudio.ai/)**: 로컬에서 LLM 모델을 실행하기 위한 도구입니다.

### 2. LM Studio 설정 (중요!)

1. LM Studio를 실행하고 원하는 모델을 다운로드합니다.
* *추천 모델:* `zai-org/glm-4-9b-chat` 또는 `DeepSeek-R1` 계열 (CoT 성능이 좋습니다.)


2. 좌측 메뉴에서 **↔️ (Local Server)** 탭으로 이동합니다.
3. 상단에서 다운로드한 모델을 선택하고 녹색 **[Start Server]** 버튼을 클릭합니다.
4. 서버 주소가 `http://localhost:1234` 인지 확인합니다. (기본값)
5. `cors enable` 확인 필요

### 3. 환경 변수 설정

`.env.example` 파일을 `.env`로 복사하고 필요에 따라 `MUNG_MODEL_NAME`과 `MUNG_BASE_URL` 값을 설정하세요.

```bash
cp .env.example .env
```

### 4. 설치 및 실행

프로젝트를 클론하고 의존성을 설치한 후 실행합니다.

```bash
# 1. 프로젝트 클론
git clone https://github.com/your-username/mung-llm-cli.git
cd mung-llm-cli

# 2. 의존성 설치 (go.mod tidy)
go mod tidy

# 3. 실행 (TUI 모드)
go run main.go chat

```

## 🎮 사용 방법 (Usage)

* **질문하기:** 하단 입력창에 질문을 입력하고 `Enter`를 누르세요.
* **줄바꿈:** `Alt + Enter` (또는 터미널 설정에 따라 다름)를 눌러 여러 줄을 입력할 수 있습니다.
* **종료:** `Ctrl + C` 또는 `Esc` 키를 누르면 종료됩니다.

## 📝 라이선스 (License)

MIT License

---

Made with 💚 and 🐸 by Munggae (pjt3591oo)