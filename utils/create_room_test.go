package utils

import (
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/mynaparrot/plugnmeet-protocol/plugnmeet"
	"google.golang.org/protobuf/proto"
)

// assertInsightsNotNil verifies that every nested insights sub-message is populated.
func assertInsightsNotNil(t *testing.T, rf *plugnmeet.RoomCreateFeatures) {
	t.Helper()

	if rf.InsightsFeatures == nil {
		t.Fatalf("InsightsFeatures is nil")
	}
	if rf.InsightsFeatures.TranscriptionFeatures == nil {
		t.Fatalf("InsightsFeatures.TranscriptionFeatures is nil")
	}
	if rf.InsightsFeatures.ChatTranslationFeatures == nil {
		t.Fatalf("InsightsFeatures.ChatTranslationFeatures is nil")
	}
	if rf.InsightsFeatures.AiFeatures == nil {
		t.Fatalf("InsightsFeatures.AiFeatures is nil")
	}
	if rf.InsightsFeatures.AiFeatures.AiTextChatFeatures == nil {
		t.Fatalf("InsightsFeatures.AiFeatures.AiTextChatFeatures is nil")
	}
	if rf.InsightsFeatures.AiFeatures.MeetingSummarizationFeatures == nil {
		t.Fatalf("InsightsFeatures.AiFeatures.MeetingSummarizationFeatures is nil")
	}
}

func TestMergeRoomFeaturesNilUserUsesDefaults(t *testing.T) {
	rf := mergeRoomFeatures(nil)
	if rf == nil {
		t.Fatalf("mergeRoomFeatures(nil) returned nil")
	}
	if !proto.Equal(rf, defaultRoomFeatures) {
		t.Fatalf("mergeRoomFeatures(nil) should equal defaultRoomFeatures")
	}
	assertInsightsNotNil(t, rf)
}

func TestMergeRoomFeaturesKeepsExplicitScalarFalse(t *testing.T) {
	rf := mergeRoomFeatures(&plugnmeet.RoomCreateFeatures{
		RecordingFeatures: &plugnmeet.RecordingFeatures{
			IsAllow:      true,
			IsAllowCloud: false,
		},
	})

	if !rf.RecordingFeatures.IsAllow {
		t.Fatalf("RecordingFeatures.IsAllow should be true")
	}
	if rf.RecordingFeatures.IsAllowCloud {
		t.Fatalf("RecordingFeatures.IsAllowCloud should stay false, got true from defaults")
	}
	if rf.RecordingFeatures.IsAllowLocal {
		t.Fatalf("RecordingFeatures.IsAllowLocal should be false (set message replaces default)")
	}
	if rf.RecordingFeatures.RecorderBotOptions != nil {
		t.Fatalf("RecordingFeatures.RecorderBotOptions should stay nil when nobody sets it")
	}
	assertInsightsNotNil(t, rf)
}

func TestMergeRoomFeaturesFillsUnsetInsightsSubMessages(t *testing.T) {
	// Case B: user provides only InsightsFeatures.TranscriptionFeatures
	rf := mergeRoomFeatures(&plugnmeet.RoomCreateFeatures{
		InsightsFeatures: &plugnmeet.InsightsFeatures{
			IsAllow: true,
			TranscriptionFeatures: &plugnmeet.InsightsTranscriptionFeatures{
				IsAllow: true,
			},
		},
	})

	assertInsightsNotNil(t, rf)
	if !rf.InsightsFeatures.TranscriptionFeatures.IsAllow {
		t.Fatalf("TranscriptionFeatures.IsAllow should be true")
	}
	if rf.InsightsFeatures.TranscriptionFeatures.MaxSelectedTransLangs != 0 {
		t.Fatalf("TranscriptionFeatures.MaxSelectedTransLangs should be kept as user supplied 0, got %d",
			rf.InsightsFeatures.TranscriptionFeatures.MaxSelectedTransLangs)
	}
	if !rf.InsightsFeatures.ChatTranslationFeatures.IsAllow {
		t.Fatalf("ChatTranslationFeatures.IsAllow should come from defaults")
	}
	if rf.InsightsFeatures.ChatTranslationFeatures.MaxSelectedTransLangs != 5 {
		t.Fatalf("ChatTranslationFeatures.MaxSelectedTransLangs should come from defaults, got %d",
			rf.InsightsFeatures.ChatTranslationFeatures.MaxSelectedTransLangs)
	}
	if !rf.InsightsFeatures.AiFeatures.IsAllow {
		t.Fatalf("AiFeatures.IsAllow should come from defaults")
	}
	if !rf.InsightsFeatures.AiFeatures.AiTextChatFeatures.IsAllow {
		t.Fatalf("AiFeatures.AiTextChatFeatures.IsAllow should come from defaults")
	}
	if !rf.InsightsFeatures.AiFeatures.MeetingSummarizationFeatures.IsAllow {
		t.Fatalf("AiFeatures.MeetingSummarizationFeatures.IsAllow should come from defaults")
	}
}

func TestMergeRoomFeaturesFillsUnsetAISubMessages(t *testing.T) {
	// Case C: user provides AiFeatures.AiTextChatFeatures but omits MeetingSummarizationFeatures
	rf := mergeRoomFeatures(&plugnmeet.RoomCreateFeatures{
		InsightsFeatures: &plugnmeet.InsightsFeatures{
			IsAllow: true,
			AiFeatures: &plugnmeet.InsightsAIFeatures{
				IsAllow: true,
				AiTextChatFeatures: &plugnmeet.InsightsAITextChatFeatures{
					IsAllow: true,
				},
			},
		},
	})

	assertInsightsNotNil(t, rf)
	if !rf.InsightsFeatures.AiFeatures.AiTextChatFeatures.IsAllow {
		t.Fatalf("AiFeatures.AiTextChatFeatures.IsAllow should be true")
	}
	if !rf.InsightsFeatures.AiFeatures.MeetingSummarizationFeatures.IsAllow {
		t.Fatalf("AiFeatures.MeetingSummarizationFeatures.IsAllow should come from defaults")
	}
	// ChatTranslationFeatures was omitted on user's InsightsFeatures
	if !rf.InsightsFeatures.ChatTranslationFeatures.IsAllow {
		t.Fatalf("ChatTranslationFeatures.IsAllow should come from defaults")
	}
}

func TestMergeRoomFeaturesKeepsDeepExplicitFalse(t *testing.T) {
	rf := mergeRoomFeatures(&plugnmeet.RoomCreateFeatures{
		InsightsFeatures: &plugnmeet.InsightsFeatures{
			IsAllow: true,
			AiFeatures: &plugnmeet.InsightsAIFeatures{
				IsAllow: true,
				MeetingSummarizationFeatures: &plugnmeet.InsightsAIMeetingSummarizationFeatures{
					IsAllow: false,
				},
			},
		},
	})

	assertInsightsNotNil(t, rf)
	if rf.InsightsFeatures.AiFeatures.MeetingSummarizationFeatures.IsAllow {
		t.Fatalf("AiFeatures.MeetingSummarizationFeatures.IsAllow should stay false, got true from defaults")
	}
	if !rf.InsightsFeatures.AiFeatures.AiTextChatFeatures.IsAllow {
		t.Fatalf("AiFeatures.AiTextChatFeatures.IsAllow should come from defaults")
	}
}

func TestMergeRoomFeaturesDoesNotAliasUserMessages(t *testing.T) {
	user := &plugnmeet.RoomCreateFeatures{
		RecordingFeatures: &plugnmeet.RecordingFeatures{IsAllow: true},
		InsightsFeatures: &plugnmeet.InsightsFeatures{
			IsAllow: true,
			TranscriptionFeatures: &plugnmeet.InsightsTranscriptionFeatures{
				IsAllow: true,
			},
		},
	}

	rf := mergeRoomFeatures(user)
	rf.RecordingFeatures.IsAllowLocal = true
	rf.InsightsFeatures.TranscriptionFeatures.IsAllow = false
	rf.InsightsFeatures.ChatTranslationFeatures.IsAllow = false

	if user.RecordingFeatures.IsAllowLocal {
		t.Fatalf("user's RecordingFeatures was mutated by the merge result")
	}
	if !user.InsightsFeatures.TranscriptionFeatures.IsAllow {
		t.Fatalf("user's TranscriptionFeatures was mutated by the merge result")
	}
	if user.InsightsFeatures.ChatTranslationFeatures != nil {
		t.Fatalf("user's ChatTranslationFeatures was mutated by the merge result")
	}
}

func TestPrepareDefaultRoomFeaturesDisablesNestedInsights(t *testing.T) {
	r := &plugnmeet.CreateRoomReq{
		Metadata: &plugnmeet.RoomMetadata{
			RoomFeatures: &plugnmeet.RoomCreateFeatures{
				InsightsFeatures: &plugnmeet.InsightsFeatures{
					IsAllow: false,
					TranscriptionFeatures: &plugnmeet.InsightsTranscriptionFeatures{
						IsAllow:                true,
						IsAllowTranslation:     true,
						IsAllowSpeechSynthesis: true,
					},
				},
			},
		},
	}

	PrepareDefaultRoomFeatures(r)
	SetCreateRoomDefaultValues(r, 0, 0, nil)
	rf := r.Metadata.RoomFeatures
	assertInsightsNotNil(t, rf)

	if rf.InsightsFeatures.IsAllow {
		t.Fatalf("InsightsFeatures.IsAllow should be false")
	}
	if rf.InsightsFeatures.TranscriptionFeatures.IsAllow {
		t.Fatalf("InsightsFeatures.TranscriptionFeatures.IsAllow should be false")
	}
	if rf.InsightsFeatures.ChatTranslationFeatures.IsAllow {
		t.Fatalf("InsightsFeatures.ChatTranslationFeatures.IsAllow should be false")
	}
	if rf.InsightsFeatures.AiFeatures.IsAllow {
		t.Fatalf("InsightsFeatures.AiFeatures.IsAllow should be false")
	}
	if rf.InsightsFeatures.AiFeatures.AiTextChatFeatures.IsAllow {
		t.Fatalf("InsightsFeatures.AiFeatures.AiTextChatFeatures.IsAllow should be false")
	}
	if rf.InsightsFeatures.AiFeatures.MeetingSummarizationFeatures.IsAllow {
		t.Fatalf("InsightsFeatures.AiFeatures.MeetingSummarizationFeatures.IsAllow should be false")
	}
}

func TestPrepareDefaultRoomFeaturesKeepsInsightsEnabled(t *testing.T) {
	r := &plugnmeet.CreateRoomReq{
		Metadata: &plugnmeet.RoomMetadata{
			RoomFeatures: &plugnmeet.RoomCreateFeatures{
				InsightsFeatures: &plugnmeet.InsightsFeatures{
					IsAllow: true,
					AiFeatures: &plugnmeet.InsightsAIFeatures{
						IsAllow: true,
						AiTextChatFeatures: &plugnmeet.InsightsAITextChatFeatures{
							IsAllow: true,
						},
					},
				},
			},
		},
	}

	PrepareDefaultRoomFeatures(r)
	rf := r.Metadata.RoomFeatures
	assertInsightsNotNil(t, rf)

	if !rf.InsightsFeatures.AiFeatures.MeetingSummarizationFeatures.IsAllow {
		t.Fatalf("AiFeatures.MeetingSummarizationFeatures.IsAllow should come from defaults")
	}
	if !rf.InsightsFeatures.TranscriptionFeatures.IsAllow {
		t.Fatalf("TranscriptionFeatures.IsAllow should come from defaults")
	}
}

func TestMergeRoomFeaturesKeepsExplicitTopLevelFalse(t *testing.T) {
	rf := mergeRoomFeatures(&plugnmeet.RoomCreateFeatures{
		AllowWebcams:            false,
		AllowScreenShare:        false,
		AllowViewOtherWebcams:   false,
		AllowViewOtherUsersList: false,
		EnableAnalytics:         false,
	})

	if rf.AllowWebcams {
		t.Fatalf("AllowWebcams should stay false, got true from defaults")
	}
	if rf.AllowScreenShare {
		t.Fatalf("AllowScreenShare should stay false, got true from defaults")
	}
	if rf.AllowViewOtherWebcams {
		t.Fatalf("AllowViewOtherWebcams should stay false, got true from defaults")
	}
	if rf.AllowViewOtherUsersList {
		t.Fatalf("AllowViewOtherUsersList should stay false, got true from defaults")
	}
	if rf.EnableAnalytics {
		t.Fatalf("EnableAnalytics should stay false, got true from defaults")
	}
	assertInsightsNotNil(t, rf)
}

func TestPrepareDefaultRoomFeaturesKeepsExplicitTopLevelFalse(t *testing.T) {
	r := &plugnmeet.CreateRoomReq{
		Metadata: &plugnmeet.RoomMetadata{
			RoomFeatures: &plugnmeet.RoomCreateFeatures{
				AllowWebcams:            false,
				AllowScreenShare:        false,
				AllowViewOtherWebcams:   false,
				AllowViewOtherUsersList: false,
				EnableAnalytics:         false,
			},
		},
	}

	PrepareDefaultRoomFeatures(r)
	rf := r.Metadata.RoomFeatures

	if rf.AllowWebcams {
		t.Fatalf("AllowWebcams should stay false, got true from defaults")
	}
	if rf.AllowScreenShare {
		t.Fatalf("AllowScreenShare should stay false, got true from defaults")
	}
	if rf.AllowViewOtherWebcams {
		t.Fatalf("AllowViewOtherWebcams should stay false, got true from defaults")
	}
	if rf.AllowViewOtherUsersList {
		t.Fatalf("AllowViewOtherUsersList should stay false, got true from defaults")
	}
	if rf.EnableAnalytics {
		t.Fatalf("EnableAnalytics should stay false, got true from defaults")
	}
}

func TestMergeRoomFeaturesFillsUnsetOptionalBools(t *testing.T) {
	rf := mergeRoomFeatures(&plugnmeet.RoomCreateFeatures{})

	if rf.AllowVirtualBg == nil || !*rf.AllowVirtualBg {
		t.Fatalf("AllowVirtualBg should come from defaults as true")
	}
	if rf.AllowRaiseHand == nil || !*rf.AllowRaiseHand {
		t.Fatalf("AllowRaiseHand should come from defaults as true")
	}
	if rf.AllowReactions == nil || !*rf.AllowReactions {
		t.Fatalf("AllowReactions should come from defaults as true")
	}
}

func TestMergeRoomFeaturesKeepsExplicitOptionalFalse(t *testing.T) {
	rf := mergeRoomFeatures(&plugnmeet.RoomCreateFeatures{
		AllowVirtualBg: new(false),
		AllowRaiseHand: new(false),
		AllowReactions: new(false),
	})

	if rf.AllowVirtualBg == nil || *rf.AllowVirtualBg {
		t.Fatalf("explicit AllowVirtualBg=false should be preserved")
	}
	if rf.AllowRaiseHand == nil || *rf.AllowRaiseHand {
		t.Fatalf("explicit AllowRaiseHand=false should be preserved")
	}
	if rf.AllowReactions == nil || *rf.AllowReactions {
		t.Fatalf("explicit AllowReactions=false should be preserved")
	}
}

// newRoomDefaultSettings builds shared default settings with every field populated,
// independently of any previously built instance.
func newRoomDefaultSettings(maxNumBreakoutRooms *uint32) *RoomDefaultSettings {
	maxParticipants := uint32(100)
	maxDuration := uint64(7200)
	maxPreloadedWhiteboardFileSize := "30"
	maxPreloadedWhiteboardFileSizeByte := uint64(30 * 1024 * 1024)

	return &RoomDefaultSettings{
		MaxParticipants:                    &maxParticipants,
		MaxDuration:                        &maxDuration,
		MaxNumBreakoutRooms:                maxNumBreakoutRooms,
		MaxPreloadedWhiteboardFileSize:     &maxPreloadedWhiteboardFileSize,
		MaxPreloadedWhiteboardFileSizeByte: &maxPreloadedWhiteboardFileSizeByte,
	}
}

// newRoomCreateReq builds a request with the given breakout room limit.
func newRoomCreateReq(allowedNumberRooms uint32) *plugnmeet.CreateRoomReq {
	return &plugnmeet.CreateRoomReq{
		Metadata: &plugnmeet.RoomMetadata{
			RoomFeatures: &plugnmeet.RoomCreateFeatures{
				BreakoutRoomFeatures: &plugnmeet.BreakoutRoomFeatures{
					IsAllow:            true,
					AllowedNumberRooms: allowedNumberRooms,
				},
			},
		},
	}
}

func cloneUint32Ptr(v *uint32) *uint32 {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

func TestSetDefaultRoomSettingsBreakoutRoomLimit(t *testing.T) {
	zero := uint32(0)
	belowCap := uint32(5)
	atCap := BreakoutRoomMaxCap
	aboveCap := uint32(BreakoutRoomMaxCap + 8)

	tests := []struct {
		name              string
		maxNumBreakout    *uint32
		requestedRooms    uint32
		wantAllowedNumber uint32
	}{
		{
			name:              "nil setting falls back to cap",
			maxNumBreakout:    nil,
			requestedRooms:    100,
			wantAllowedNumber: BreakoutRoomMaxCap,
		},
		{
			name:              "zero setting falls back to cap",
			maxNumBreakout:    &zero,
			requestedRooms:    100,
			wantAllowedNumber: BreakoutRoomMaxCap,
		},
		{
			name:              "below cap uses configured value",
			maxNumBreakout:    &belowCap,
			requestedRooms:    100,
			wantAllowedNumber: belowCap,
		},
		{
			name:              "below cap keeps smaller request",
			maxNumBreakout:    &belowCap,
			requestedRooms:    3,
			wantAllowedNumber: 3,
		},
		{
			name:              "at cap keeps cap",
			maxNumBreakout:    &atCap,
			requestedRooms:    100,
			wantAllowedNumber: BreakoutRoomMaxCap,
		},
		{
			name:              "above cap clamps request to cap",
			maxNumBreakout:    &aboveCap,
			requestedRooms:    100,
			wantAllowedNumber: BreakoutRoomMaxCap,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// the snapshot owns its own copy, so a mutation of s cannot hide behind a shared pointer
			s := newRoomDefaultSettings(cloneUint32Ptr(tc.maxNumBreakout))
			settingsBefore := newRoomDefaultSettings(cloneUint32Ptr(tc.maxNumBreakout))
			maxNumBefore := s.MaxNumBreakoutRooms

			for i := 0; i < 3; i++ {
				r := newRoomCreateReq(tc.requestedRooms)
				SetDefaultRoomSettings(s, r)

				if got := r.Metadata.RoomFeatures.BreakoutRoomFeatures.AllowedNumberRooms; got != tc.wantAllowedNumber {
					t.Fatalf("call %d: AllowedNumberRooms = %d, want %d", i, got, tc.wantAllowedNumber)
				}
				if s.MaxNumBreakoutRooms != maxNumBefore {
					t.Fatalf("call %d: shared settings MaxNumBreakoutRooms was re-pointed", i)
				}
				if !reflect.DeepEqual(settingsBefore, s) {
					t.Fatalf("call %d: shared settings changed: got %+v, want %+v", i, s, settingsBefore)
				}
			}
		})
	}
}

func TestSetDefaultRoomSettingsNilSettings(t *testing.T) {
	r := newRoomCreateReq(100)

	SetDefaultRoomSettings(nil, r)

	if got := r.Metadata.RoomFeatures.BreakoutRoomFeatures.AllowedNumberRooms; got != 100 {
		t.Fatalf("AllowedNumberRooms = %d, want unchanged 100", got)
	}
	if r.MaxParticipants != nil {
		t.Fatalf("MaxParticipants should stay nil without default settings")
	}
}

func TestSetDefaultRoomSettingsConcurrentSharedSettings(t *testing.T) {
	maxNum := uint32(BreakoutRoomMaxCap + 8)
	s := newRoomDefaultSettings(&maxNum)
	settingsBefore := newRoomDefaultSettings(cloneUint32Ptr(&maxNum))

	const workers = 32
	requests := make([]*plugnmeet.CreateRoomReq, workers)
	for i := range requests {
		requests[i] = newRoomCreateReq(100)
	}

	var wg sync.WaitGroup
	wg.Add(workers)
	for _, r := range requests {
		go func(r *plugnmeet.CreateRoomReq) {
			defer wg.Done()
			SetDefaultRoomSettings(s, r)
		}(r)
	}
	wg.Wait()

	for i, r := range requests {
		if got := r.Metadata.RoomFeatures.BreakoutRoomFeatures.AllowedNumberRooms; got != BreakoutRoomMaxCap {
			t.Fatalf("request %d: AllowedNumberRooms = %d, want %d", i, got, BreakoutRoomMaxCap)
		}
		if r.EmptyTimeout == nil || *r.EmptyTimeout != 1800 {
			t.Fatalf("request %d: EmptyTimeout default was not applied", i)
		}
	}
	if *s.MaxNumBreakoutRooms != BreakoutRoomMaxCap+8 {
		t.Fatalf("shared settings MaxNumBreakoutRooms = %d, want %d", *s.MaxNumBreakoutRooms, BreakoutRoomMaxCap+8)
	}
	if !reflect.DeepEqual(settingsBefore, s) {
		t.Fatalf("shared settings changed: got %+v, want %+v", s, settingsBefore)
	}
}

func TestPrepareDefaultRoomFeaturesOwnsTemplateRevision(t *testing.T) {
	tests := []struct {
		name             string
		features         *plugnmeet.TemplateFeatures
		wantTemplateId   string
		wantDisable      bool
		wantLockForUsers bool
	}{
		{name: "initializes missing template features"},
		{
			name: "overwrites caller revision",
			features: &plugnmeet.TemplateFeatures{
				TemplateId:           "stage",
				DisableRuntimeChange: true,
				LockForUsers:         true,
				Revision:             42,
			},
			wantTemplateId:   "stage",
			wantDisable:      true,
			wantLockForUsers: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &plugnmeet.CreateRoomReq{
				RoomId: "room-1",
				Metadata: &plugnmeet.RoomMetadata{
					RoomFeatures: &plugnmeet.RoomCreateFeatures{TemplateFeatures: tt.features},
				},
			}

			before := uint64(time.Now().UnixMilli())
			PrepareDefaultRoomFeatures(r)
			after := uint64(time.Now().UnixMilli())

			got := r.Metadata.RoomFeatures.TemplateFeatures
			if got == nil {
				t.Fatal("TemplateFeatures is nil")
			}
			if got.Revision < before || got.Revision > after {
				t.Fatalf("revision = %d, want server time between %d and %d", got.Revision, before, after)
			}
			if got.TemplateId != tt.wantTemplateId || got.DisableRuntimeChange != tt.wantDisable || got.LockForUsers != tt.wantLockForUsers {
				t.Fatalf("TemplateFeatures = %+v, want template=%q disable=%v lock=%v",
					got, tt.wantTemplateId, tt.wantDisable, tt.wantLockForUsers)
			}
		})
	}
}
