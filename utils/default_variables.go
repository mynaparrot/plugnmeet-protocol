package utils

import "github.com/mynaparrot/plugnmeet-protocol/plugnmeet"

const (
	BreakoutRoomMaxCap              uint32 = 16
	AIAgentMaxConcurrentSessionsCap uint32 = 16
)

var (
	defaultRecordingFeatures = &plugnmeet.RecordingFeatures{
		IsAllow:                  true,
		IsAllowCloud:             true,
		IsAllowLocal:             true,
		EnableAutoCloudRecording: false,
	}

	defaultChatFeatures = &plugnmeet.ChatFeatures{
		IsAllow:           true,
		IsAllowFileUpload: true,
	}

	defaultSharedNotePadFeatures = &plugnmeet.SharedNotePadFeatures{
		IsAllow: true,
	}

	defaultWhiteboardFeatures = &plugnmeet.WhiteboardFeatures{
		IsAllow: true,
	}

	defaultExternalMediaPlayerFeatures = &plugnmeet.ExternalMediaPlayerFeatures{
		IsAllow: true,
	}

	defaultWaitingRoomFeatures = &plugnmeet.WaitingRoomFeatures{
		IsActive: false,
	}

	defaultBreakoutRoomFeatures = &plugnmeet.BreakoutRoomFeatures{
		IsAllow:            true,
		AllowedNumberRooms: 6,
	}

	defaultDisplayExternalLinkFeatures = &plugnmeet.DisplayExternalLinkFeatures{
		IsAllow: true,
	}

	defaultIngressFeatures = &plugnmeet.IngressFeatures{
		IsAllow: true,
	}

	defaultEndToEndEncryptionFeatures = &plugnmeet.EndToEndEncryptionFeatures{
		IsEnabled: false,
	}

	defaultPollsFeatures = &plugnmeet.PollsFeatures{
		IsAllow: true,
	}

	defaultInsightsFeatures = &plugnmeet.InsightsFeatures{
		IsAllow: true,
		TranscriptionFeatures: &plugnmeet.InsightsTranscriptionFeatures{
			IsAllow:               true,
			MaxSelectedTransLangs: 2,
		},
		ChatTranslationFeatures: &plugnmeet.InsightsChatTranslationFeatures{
			IsAllow:               true,
			MaxSelectedTransLangs: 5,
		},
		AiFeatures: &plugnmeet.InsightsAIFeatures{
			IsAllow: true,
			AiTextChatFeatures: &plugnmeet.InsightsAITextChatFeatures{
				IsAllow: true,
			},
			MeetingSummarizationFeatures: &plugnmeet.InsightsAIMeetingSummarizationFeatures{
				IsAllow: true,
			},
		},
		AiAgentFeatures: &plugnmeet.InsightsAIAgentFeatures{
			IsAllow: false,
		},
	}

	defaultSipDialInFeatures = &plugnmeet.SipDialInFeatures{
		IsAllow: true,
	}

	defaultExternalBroadcastingFeatures = &plugnmeet.ExternalBroadcastingFeatures{
		IsAllow:     true,
		IsAllowRtmp: true,
	}

	defaultCountdownTimerFeatures = &plugnmeet.CountdownTimerFeatures{
		IsAllow: true,
	}

	defaultTemplateFeatures = &plugnmeet.TemplateFeatures{}

	defaultRoomFeatures = &plugnmeet.RoomCreateFeatures{
		AllowWebcams:                 true,
		MuteOnStart:                  false,
		AllowScreenShare:             true,
		AllowViewOtherWebcams:        true,
		AllowViewOtherUsersList:      true,
		AdminOnlyWebcams:             false,
		EnableAnalytics:              true,
		AllowVirtualBg:               new(true),
		AllowRaiseHand:               new(true),
		AllowReactions:               new(true),
		RecordingFeatures:            defaultRecordingFeatures,
		ChatFeatures:                 defaultChatFeatures,
		SharedNotePadFeatures:        defaultSharedNotePadFeatures,
		WhiteboardFeatures:           defaultWhiteboardFeatures,
		ExternalMediaPlayerFeatures:  defaultExternalMediaPlayerFeatures,
		WaitingRoomFeatures:          defaultWaitingRoomFeatures,
		BreakoutRoomFeatures:         defaultBreakoutRoomFeatures,
		DisplayExternalLinkFeatures:  defaultDisplayExternalLinkFeatures,
		IngressFeatures:              defaultIngressFeatures,
		EndToEndEncryptionFeatures:   defaultEndToEndEncryptionFeatures,
		PollsFeatures:                defaultPollsFeatures,
		InsightsFeatures:             defaultInsightsFeatures,
		SipDialInFeatures:            defaultSipDialInFeatures,
		ExternalBroadcastingFeatures: defaultExternalBroadcastingFeatures,
		CountdownTimerFeatures:       defaultCountdownTimerFeatures,
		TemplateFeatures:             defaultTemplateFeatures,
	}

	defaultLockSettings = &plugnmeet.LockSettings{
		LockWhiteboard:    new(true),
		LockScreenSharing: new(true),
		LockSharedNotepad: new(true),
	}

	defaultCopyrightConf = &plugnmeet.CopyrightConf{
		Display: true,
		Text:    "Powered by <a href=\"https://www.plugnmeet.org\" target=\"_blank\">plugNmeet</a>",
	}
)
