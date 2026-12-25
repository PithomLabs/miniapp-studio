// Command voice-lookup is a runnable Miniapp-shaped voice loop over the
// sdk agent and voice verbs (ADR-0024): voice in, bounded agent turn
// with a tool call, voice out. Hooks are scripted inline so the program
// runs key-free with no network; in production the runtime executor
// binds these hooks to the live engine and providers. Run it with:
//
//	go run ./examples/voice-lookup
package main

import (
	"fmt"
	"os"
	"strings"

	sdk "github.com/PithomLabs/miniapp-studio/sdk"
)

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "voice-lookup: %v\n", err)
	os.Exit(1)
}

func main() {
	// Scripted hooks stand in for the runtime executor. A Miniapp never
	// touches providers directly: it calls sdk verbs and the executor
	// supplies these functions.
	task := sdk.NewTask("demo-ten", "demo-user", sdk.TaskHooks{
		VoiceTranscribe: func(site string, req sdk.VoiceTranscribeRequest) ([]sdk.VoiceSegment, error) {
			fmt.Printf("[stt provider=%s audio=%d bytes]\n", req.Provider, len(req.Audio))
			return []sdk.VoiceSegment{{Text: "look up acme corporation", Final: true}}, nil
		},
		Agent: func(site string, req sdk.AgentRequest) (sdk.AgentResult, error) {
			fmt.Printf("[agent %s tools=%s]\n", req.Agent, strings.Join(req.Tools, ","))
			return sdk.AgentResult{
				Text: "Acme Corporation: active account, tier two.",
				ToolCalls: []sdk.AgentToolCall{{
					Name:   "demo.lookup",
					Args:   `{"q":"acme"}`,
					Result: `{"ok":true}`,
					Routed: "inline",
				}},
				Turns: 2,
			}, nil
		},
		VoiceSynthesize: func(site string, req sdk.VoiceSynthesizeRequest) (sdk.VoiceAudio, error) {
			fmt.Printf("[tts provider=%s chars=%d]\n", req.Provider, len(req.Text))
			return sdk.VoiceAudio{
				Audio:  []byte("audio-bytes-for:" + req.Text),
				Format: sdk.VoiceFormatMP3,
			}, nil
		},
	})

	const site = "voice-site"

	// 1. Voice in: PCM16 mono 16kHz bytes become text.
	segs, err := sdk.VoiceTranscribe(task, site, sdk.VoiceTranscribeRequest{
		Provider: sdk.VoiceDeepgram,
		Audio:    []byte{1, 2, 3, 4}, // scripted hook ignores content
	})
	if err != nil {
		fatal(err)
	}
	var heard []string
	for _, s := range segs {
		heard = append(heard, s.Text)
	}
	fmt.Printf("heard: %q\n", strings.Join(heard, " "))

	// 2. Bounded brain: one turn, declared tools only.
	res, err := sdk.AgentTurn(task, site, sdk.AgentRequest{
		Agent: "voice-agent",
		Input: strings.Join(heard, " "),
		Tools: []string{"demo.lookup"},
	})
	if err != nil {
		fatal(err)
	}
	for _, c := range res.ToolCalls {
		fmt.Printf("tool: %s %s -> %s (%s)\n", c.Name, c.Args, c.Result, c.Routed)
	}
	fmt.Printf("answer: %q (turns=%d)\n", res.Text, res.Turns)

	// 3. Voice out: text becomes audio bytes.
	out, err := sdk.VoiceSynthesize(task, site, sdk.VoiceSynthesizeRequest{
		Provider: sdk.VoiceDeepgram,
		Text:     res.Text,
		Format:   sdk.VoiceFormatMP3,
	})
	if err != nil {
		fatal(err)
	}
	fmt.Printf("spoken: %d bytes, format=%s\n", len(out.Audio), out.Format)
}
