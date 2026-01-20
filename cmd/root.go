package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

// rootCmd은 모든 하위 명령어의 베이스가 됩니다. (예: mungae [command])
var rootCmd = &cobra.Command{
	Use:   "mungae",
	Short: "개발자를 돕는 AI 에이전트 멍개",
	Long: `멍개(Mungae)는 당신의 터미널에 상주하는 귀여운 AI 비서입니다.
Go언어로 만들어져 빠르고 강력합니다!`,
}

// Execute는 main.go에서 호출됩니다.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// 멍개: 여기다가 전역 플래그(flags)를 설정할 수 있다 개!
	// 예: --verbose, --config 등
}
