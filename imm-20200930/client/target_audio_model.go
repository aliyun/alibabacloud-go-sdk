// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTargetAudio interface {
	dara.Model
	String() string
	GoString() string
	SetDisableAudio(v bool) *TargetAudio
	GetDisableAudio() *bool
	SetFilterAudio(v *TargetAudioFilterAudio) *TargetAudio
	GetFilterAudio() *TargetAudioFilterAudio
	SetStream(v []*int64) *TargetAudio
	GetStream() []*int64
	SetTranscodeAudio(v *TargetAudioTranscodeAudio) *TargetAudio
	GetTranscodeAudio() *TargetAudioTranscodeAudio
}

type TargetAudio struct {
	// Specifies whether to disable audio processing. Valid values:
	//
	// - true: Disables audio processing. The output file does not contain an audio stream.
	//
	// - false: Does not disable audio processing.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	DisableAudio *bool `json:"DisableAudio,omitempty" xml:"DisableAudio,omitempty"`
	// The audio processing parameters. This parameter is invalid when the **TranscodeAudio*	- parameter is empty or **TranscodeAudio.Codec*	- is set to copy.
	//
	// > This parameter is not supported when the API is GenerateVideoPlaylist.
	FilterAudio *TargetAudioFilterAudio `json:"FilterAudio,omitempty" xml:"FilterAudio,omitempty" type:"Struct"`
	// The list of audio stream index numbers in the source file to be processed. An empty value indicates that the audio stream with the smallest index number (the first audio stream) is processed. This is the default value. An index number greater than 100 indicates that all audio streams are processed.
	//
	// - Example: `[0,1]` processes the audio streams with index numbers 0 and 1. `[1]` processes the audio stream with index number 1. `[101]` processes all audio streams.
	//
	// > Only audio streams with existing index numbers are processed. If the audio stream corresponding to an index number does not exist, the index number is ignored.
	Stream []*int64 `json:"Stream,omitempty" xml:"Stream,omitempty" type:"Repeated"`
	// The audio transcoding parameters. An empty value indicates that audio processing is disabled and the output file does not contain an audio stream.
	//
	// > Do not disable audio processing by setting this parameter to an empty value.
	TranscodeAudio *TargetAudioTranscodeAudio `json:"TranscodeAudio,omitempty" xml:"TranscodeAudio,omitempty" type:"Struct"`
}

func (s TargetAudio) String() string {
	return dara.Prettify(s)
}

func (s TargetAudio) GoString() string {
	return s.String()
}

func (s *TargetAudio) GetDisableAudio() *bool {
	return s.DisableAudio
}

func (s *TargetAudio) GetFilterAudio() *TargetAudioFilterAudio {
	return s.FilterAudio
}

func (s *TargetAudio) GetStream() []*int64 {
	return s.Stream
}

func (s *TargetAudio) GetTranscodeAudio() *TargetAudioTranscodeAudio {
	return s.TranscodeAudio
}

func (s *TargetAudio) SetDisableAudio(v bool) *TargetAudio {
	s.DisableAudio = &v
	return s
}

func (s *TargetAudio) SetFilterAudio(v *TargetAudioFilterAudio) *TargetAudio {
	s.FilterAudio = v
	return s
}

func (s *TargetAudio) SetStream(v []*int64) *TargetAudio {
	s.Stream = v
	return s
}

func (s *TargetAudio) SetTranscodeAudio(v *TargetAudioTranscodeAudio) *TargetAudio {
	s.TranscodeAudio = v
	return s
}

func (s *TargetAudio) Validate() error {
	if s.FilterAudio != nil {
		if err := s.FilterAudio.Validate(); err != nil {
			return err
		}
	}
	if s.TranscodeAudio != nil {
		if err := s.TranscodeAudio.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TargetAudioFilterAudio struct {
	// Specifies whether to mix all audio tracks into a single track. Valid values:
	//
	// - false: No.
	//
	// - true: Yes.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	Mixing *bool `json:"Mixing,omitempty" xml:"Mixing,omitempty"`
}

func (s TargetAudioFilterAudio) String() string {
	return dara.Prettify(s)
}

func (s TargetAudioFilterAudio) GoString() string {
	return s.String()
}

func (s *TargetAudioFilterAudio) GetMixing() *bool {
	return s.Mixing
}

func (s *TargetAudioFilterAudio) SetMixing(v bool) *TargetAudioFilterAudio {
	s.Mixing = &v
	return s
}

func (s *TargetAudioFilterAudio) Validate() error {
	return dara.Validate(s)
}

type TargetAudioTranscodeAudio struct {
	// The audio bitrate. This parameter is mutually exclusive with the **Quality*	- parameter. Unit: bits per second (bps). Valid values: 1000 to 10000000.
	//
	// example:
	//
	// 64000
	Bitrate *int32 `json:"Bitrate,omitempty" xml:"Bitrate,omitempty"`
	// The audio bitrate option. Valid values:
	//
	// - fixed: Always uses the specified target audio bitrate.
	//
	// - adaptive: Uses the source audio bitrate if it is lower than the specified target audio bitrate.
	//
	// - fall: Returns a failure if the source audio bitrate is lower than the specified target audio bitrate.
	//
	// Default value:
	//
	// - When the API is CreateMediaConvert, the default value is fixed.
	//
	// - When the API is GenerateVideoPlaylist, the default value is adaptive.
	//
	// > This parameter must be set together with the **Bitrate*	- parameter.
	//
	// example:
	//
	// fixed
	BitrateOption *string `json:"BitrateOption,omitempty" xml:"BitrateOption,omitempty"`
	// The audio sampling bit depth. Valid values: 16 and 24.
	//
	// 	Notice: This parameter is valid only when **Codec*	- is set to flac.
	//
	// example:
	//
	// 16
	BitsPerSample *int32 `json:"BitsPerSample,omitempty" xml:"BitsPerSample,omitempty"`
	// The number of audio channels. By default, the number of channels in the source audio is retained. Valid values: 1 to 8.
	//
	// > The number of supported channels varies by format. mp3 supports only mono and stereo. ac3 supports up to 6 channels (5.1). amr supports only mono.
	//
	// example:
	//
	// 2
	Channel *int32 `json:"Channel,omitempty" xml:"Channel,omitempty"`
	// The audio encoding format. Valid values:
	//
	// - When the API is CreateMediaConvert: copy (default), mp3, vorbis, aac, flac, ac3, opus, and amr.
	//
	// - When the API is GenerateVideoPlaylist: aac (default).
	//
	// > When this parameter is set to copy, the audio streams to be processed are directly copied to the output file. In this case, the other parameters under **TranscodeAudio*	- are invalid. The copy value cannot be used for audio concatenation and is typically used in remuxing scenarios.
	//
	// example:
	//
	// aac
	Codec *string `json:"Codec,omitempty" xml:"Codec,omitempty"`
	// The audio quality. This parameter is mutually exclusive with the **Bitrate*	- parameter. Valid values: 0 to 100. A larger value indicates higher quality.
	//
	// example:
	//
	// 6
	Quality *int32 `json:"Quality,omitempty" xml:"Quality,omitempty"`
	// The audio sampling rate. Unit: Hz. By default, the sampling rate of the source audio is retained. Valid values: 8000, 12025, 12000, 16000, 22050, 24000, 32000, 44100, 48000, 64000, 88200, and 96000.
	//
	// > The supported sampling rates vary by format. mp3 supports only 48 kHz and below. opus supports 8 kHz, 12 kHz, 16 kHz, 24 kHz, and 48 kHz. ac3 supports 32 kHz, 44.1 kHz, and 48 kHz. amr supports only 8 kHz and 16 kHz.
	//
	// example:
	//
	// 12050
	SampleRate *int32 `json:"SampleRate,omitempty" xml:"SampleRate,omitempty"`
	// The audio sampling rate option. Valid values:
	//
	// - fixed: Always uses the specified target audio sampling rate.
	//
	// - adaptive: Uses the source audio sampling rate if it is lower than the specified target audio sampling rate.
	//
	// - fall: Returns a failure if the source audio sampling rate is lower than the specified target audio sampling rate.
	//
	// Default value:
	//
	// - When the API is CreateMediaConvert, the default value is fixed.
	//
	// - When the API is GenerateVideoPlaylist, the default value is adaptive.
	//
	// > This parameter must be set together with the **SampleRate*	- parameter.
	//
	// example:
	//
	// fixed
	SampleRateOption *string `json:"SampleRateOption,omitempty" xml:"SampleRateOption,omitempty"`
}

func (s TargetAudioTranscodeAudio) String() string {
	return dara.Prettify(s)
}

func (s TargetAudioTranscodeAudio) GoString() string {
	return s.String()
}

func (s *TargetAudioTranscodeAudio) GetBitrate() *int32 {
	return s.Bitrate
}

func (s *TargetAudioTranscodeAudio) GetBitrateOption() *string {
	return s.BitrateOption
}

func (s *TargetAudioTranscodeAudio) GetBitsPerSample() *int32 {
	return s.BitsPerSample
}

func (s *TargetAudioTranscodeAudio) GetChannel() *int32 {
	return s.Channel
}

func (s *TargetAudioTranscodeAudio) GetCodec() *string {
	return s.Codec
}

func (s *TargetAudioTranscodeAudio) GetQuality() *int32 {
	return s.Quality
}

func (s *TargetAudioTranscodeAudio) GetSampleRate() *int32 {
	return s.SampleRate
}

func (s *TargetAudioTranscodeAudio) GetSampleRateOption() *string {
	return s.SampleRateOption
}

func (s *TargetAudioTranscodeAudio) SetBitrate(v int32) *TargetAudioTranscodeAudio {
	s.Bitrate = &v
	return s
}

func (s *TargetAudioTranscodeAudio) SetBitrateOption(v string) *TargetAudioTranscodeAudio {
	s.BitrateOption = &v
	return s
}

func (s *TargetAudioTranscodeAudio) SetBitsPerSample(v int32) *TargetAudioTranscodeAudio {
	s.BitsPerSample = &v
	return s
}

func (s *TargetAudioTranscodeAudio) SetChannel(v int32) *TargetAudioTranscodeAudio {
	s.Channel = &v
	return s
}

func (s *TargetAudioTranscodeAudio) SetCodec(v string) *TargetAudioTranscodeAudio {
	s.Codec = &v
	return s
}

func (s *TargetAudioTranscodeAudio) SetQuality(v int32) *TargetAudioTranscodeAudio {
	s.Quality = &v
	return s
}

func (s *TargetAudioTranscodeAudio) SetSampleRate(v int32) *TargetAudioTranscodeAudio {
	s.SampleRate = &v
	return s
}

func (s *TargetAudioTranscodeAudio) SetSampleRateOption(v string) *TargetAudioTranscodeAudio {
	s.SampleRateOption = &v
	return s
}

func (s *TargetAudioTranscodeAudio) Validate() error {
	return dara.Validate(s)
}
