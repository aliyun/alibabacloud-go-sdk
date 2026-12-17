// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *AddTemplateResponseBody
	GetRequestId() *string
	SetTemplate(v *AddTemplateResponseBodyTemplate) *AddTemplateResponseBody
	GetTemplate() *AddTemplateResponseBodyTemplate
}

type AddTemplateResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// FA258E67-09B8-4EAA-8F33-BA567834A2C3
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The details of the transcoding template.
	Template *AddTemplateResponseBodyTemplate `json:"Template,omitempty" xml:"Template,omitempty" type:"Struct"`
}

func (s AddTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *AddTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddTemplateResponseBody) GetTemplate() *AddTemplateResponseBodyTemplate {
	return s.Template
}

func (s *AddTemplateResponseBody) SetRequestId(v string) *AddTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddTemplateResponseBody) SetTemplate(v *AddTemplateResponseBodyTemplate) *AddTemplateResponseBody {
	s.Template = v
	return s
}

func (s *AddTemplateResponseBody) Validate() error {
	if s.Template != nil {
		if err := s.Template.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AddTemplateResponseBodyTemplate struct {
	// The audio codec configuration.
	Audio *AddTemplateResponseBodyTemplateAudio `json:"Audio,omitempty" xml:"Audio,omitempty" type:"Struct"`
	// The container.
	Container *AddTemplateResponseBodyTemplateContainer `json:"Container,omitempty" xml:"Container,omitempty" type:"Struct"`
	// The ID of the transcoding template. Save this ID for subsequent calls to other related API operations.
	//
	// example:
	//
	// 16f01ad6175e4230ac42bb5182cd****
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The transcoding muxing configuration.
	MuxConfig *AddTemplateResponseBodyTemplateMuxConfig `json:"MuxConfig,omitempty" xml:"MuxConfig,omitempty" type:"Struct"`
	// The name of the template.
	//
	// example:
	//
	// mps-example
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The status of the template.
	//
	// - **Normal**: The template is normal.
	//
	// - **Deleted**: The template is deleted.
	//
	// example:
	//
	// Normal
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// The general transcoding configuration.
	TransConfig *AddTemplateResponseBodyTemplateTransConfig `json:"TransConfig,omitempty" xml:"TransConfig,omitempty" type:"Struct"`
	// The video codec configuration.
	Video *AddTemplateResponseBodyTemplateVideo `json:"Video,omitempty" xml:"Video,omitempty" type:"Struct"`
}

func (s AddTemplateResponseBodyTemplate) String() string {
	return dara.Prettify(s)
}

func (s AddTemplateResponseBodyTemplate) GoString() string {
	return s.String()
}

func (s *AddTemplateResponseBodyTemplate) GetAudio() *AddTemplateResponseBodyTemplateAudio {
	return s.Audio
}

func (s *AddTemplateResponseBodyTemplate) GetContainer() *AddTemplateResponseBodyTemplateContainer {
	return s.Container
}

func (s *AddTemplateResponseBodyTemplate) GetId() *string {
	return s.Id
}

func (s *AddTemplateResponseBodyTemplate) GetMuxConfig() *AddTemplateResponseBodyTemplateMuxConfig {
	return s.MuxConfig
}

func (s *AddTemplateResponseBodyTemplate) GetName() *string {
	return s.Name
}

func (s *AddTemplateResponseBodyTemplate) GetState() *string {
	return s.State
}

func (s *AddTemplateResponseBodyTemplate) GetTransConfig() *AddTemplateResponseBodyTemplateTransConfig {
	return s.TransConfig
}

func (s *AddTemplateResponseBodyTemplate) GetVideo() *AddTemplateResponseBodyTemplateVideo {
	return s.Video
}

func (s *AddTemplateResponseBodyTemplate) SetAudio(v *AddTemplateResponseBodyTemplateAudio) *AddTemplateResponseBodyTemplate {
	s.Audio = v
	return s
}

func (s *AddTemplateResponseBodyTemplate) SetContainer(v *AddTemplateResponseBodyTemplateContainer) *AddTemplateResponseBodyTemplate {
	s.Container = v
	return s
}

func (s *AddTemplateResponseBodyTemplate) SetId(v string) *AddTemplateResponseBodyTemplate {
	s.Id = &v
	return s
}

func (s *AddTemplateResponseBodyTemplate) SetMuxConfig(v *AddTemplateResponseBodyTemplateMuxConfig) *AddTemplateResponseBodyTemplate {
	s.MuxConfig = v
	return s
}

func (s *AddTemplateResponseBodyTemplate) SetName(v string) *AddTemplateResponseBodyTemplate {
	s.Name = &v
	return s
}

func (s *AddTemplateResponseBodyTemplate) SetState(v string) *AddTemplateResponseBodyTemplate {
	s.State = &v
	return s
}

func (s *AddTemplateResponseBodyTemplate) SetTransConfig(v *AddTemplateResponseBodyTemplateTransConfig) *AddTemplateResponseBodyTemplate {
	s.TransConfig = v
	return s
}

func (s *AddTemplateResponseBodyTemplate) SetVideo(v *AddTemplateResponseBodyTemplateVideo) *AddTemplateResponseBodyTemplate {
	s.Video = v
	return s
}

func (s *AddTemplateResponseBodyTemplate) Validate() error {
	if s.Audio != nil {
		if err := s.Audio.Validate(); err != nil {
			return err
		}
	}
	if s.Container != nil {
		if err := s.Container.Validate(); err != nil {
			return err
		}
	}
	if s.MuxConfig != nil {
		if err := s.MuxConfig.Validate(); err != nil {
			return err
		}
	}
	if s.TransConfig != nil {
		if err := s.TransConfig.Validate(); err != nil {
			return err
		}
	}
	if s.Video != nil {
		if err := s.Video.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AddTemplateResponseBodyTemplateAudio struct {
	// The audio bitrate of the output file.
	//
	// - Unit: Kbps.
	//
	// - Default value: **128**.
	//
	// example:
	//
	// 500
	Bitrate *string `json:"Bitrate,omitempty" xml:"Bitrate,omitempty"`
	// The number of audio channels. Default value: **2**.
	//
	// example:
	//
	// 2
	Channels *string `json:"Channels,omitempty" xml:"Channels,omitempty"`
	// The audio codec format. Default value: **aac**. Valid values:
	//
	// - **aac**
	//
	// - **mp3**
	//
	// - **vorbis**
	//
	// - **flac**
	//
	// example:
	//
	// aac
	Codec *string `json:"Codec,omitempty" xml:"Codec,omitempty"`
	// The audio encoding profile. When **Codec*	- is set to **aac**, valid values are:
	//
	// - **aac_low**
	//
	// - **aac_he**
	//
	// - **aac_he_v2**
	//
	// - **aac_ld**
	//
	// - **aac_eld**
	//
	// example:
	//
	// aac_low
	Profile *string `json:"Profile,omitempty" xml:"Profile,omitempty"`
	// The strength of the independent denoising algorithm.
	//
	// example:
	//
	// 5
	Qscale *string `json:"Qscale,omitempty" xml:"Qscale,omitempty"`
	// Specifies whether to remove the audio stream.
	//
	// - **true**: removes the audio stream.
	//
	// - **false**: retains the audio stream.
	//
	// - Default value: **false**.
	//
	// example:
	//
	// true
	Remove *string `json:"Remove,omitempty" xml:"Remove,omitempty"`
	// The sampling rate.
	//
	// - Unit: Hz.
	//
	// - Default value: **44100**.
	//
	// example:
	//
	// 44100
	Samplerate *string `json:"Samplerate,omitempty" xml:"Samplerate,omitempty"`
	// The volume details.
	Volume *AddTemplateResponseBodyTemplateAudioVolume `json:"Volume,omitempty" xml:"Volume,omitempty" type:"Struct"`
}

func (s AddTemplateResponseBodyTemplateAudio) String() string {
	return dara.Prettify(s)
}

func (s AddTemplateResponseBodyTemplateAudio) GoString() string {
	return s.String()
}

func (s *AddTemplateResponseBodyTemplateAudio) GetBitrate() *string {
	return s.Bitrate
}

func (s *AddTemplateResponseBodyTemplateAudio) GetChannels() *string {
	return s.Channels
}

func (s *AddTemplateResponseBodyTemplateAudio) GetCodec() *string {
	return s.Codec
}

func (s *AddTemplateResponseBodyTemplateAudio) GetProfile() *string {
	return s.Profile
}

func (s *AddTemplateResponseBodyTemplateAudio) GetQscale() *string {
	return s.Qscale
}

func (s *AddTemplateResponseBodyTemplateAudio) GetRemove() *string {
	return s.Remove
}

func (s *AddTemplateResponseBodyTemplateAudio) GetSamplerate() *string {
	return s.Samplerate
}

func (s *AddTemplateResponseBodyTemplateAudio) GetVolume() *AddTemplateResponseBodyTemplateAudioVolume {
	return s.Volume
}

func (s *AddTemplateResponseBodyTemplateAudio) SetBitrate(v string) *AddTemplateResponseBodyTemplateAudio {
	s.Bitrate = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateAudio) SetChannels(v string) *AddTemplateResponseBodyTemplateAudio {
	s.Channels = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateAudio) SetCodec(v string) *AddTemplateResponseBodyTemplateAudio {
	s.Codec = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateAudio) SetProfile(v string) *AddTemplateResponseBodyTemplateAudio {
	s.Profile = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateAudio) SetQscale(v string) *AddTemplateResponseBodyTemplateAudio {
	s.Qscale = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateAudio) SetRemove(v string) *AddTemplateResponseBodyTemplateAudio {
	s.Remove = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateAudio) SetSamplerate(v string) *AddTemplateResponseBodyTemplateAudio {
	s.Samplerate = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateAudio) SetVolume(v *AddTemplateResponseBodyTemplateAudioVolume) *AddTemplateResponseBodyTemplateAudio {
	s.Volume = v
	return s
}

func (s *AddTemplateResponseBodyTemplateAudio) Validate() error {
	if s.Volume != nil {
		if err := s.Volume.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AddTemplateResponseBodyTemplateAudioVolume struct {
	// The target volume. This parameter takes effect only when Method is set to dynamic. Unit: dB. Valid values: [-70, -5]. Default value: -6.
	//
	// example:
	//
	// -6
	IntegratedLoudnessTarget *string `json:"IntegratedLoudnessTarget,omitempty" xml:"IntegratedLoudnessTarget,omitempty"`
	// The volume adjustment level.
	//
	// - Default value: **-20**.
	//
	// - Unit: dB.
	//
	// example:
	//
	// -20
	Level *string `json:"Level,omitempty" xml:"Level,omitempty"`
	// The fluctuation range relative to the target volume. This parameter takes effect only when Method is set to dynamic. Unit: dB. Valid values: [1, 20]. Default value: 8.
	//
	// example:
	//
	// 8
	LoudnessRangeTarget *string `json:"LoudnessRangeTarget,omitempty" xml:"LoudnessRangeTarget,omitempty"`
	// The volume adjustment method. Valid values:
	//
	// - **auto**: automatic adjustment
	//
	// - **dynamic**: dynamic adjustment
	//
	// - **linear**: linear adjustment
	//
	// example:
	//
	// auto
	Method *string `json:"Method,omitempty" xml:"Method,omitempty"`
	// The volume adjustment coefficient. This parameter takes effect only when Method is set to adaptive. Valid values: [0, 1]. Default value: 0.9.
	//
	// example:
	//
	// 0.9
	PeakLevel *string `json:"PeakLevel,omitempty" xml:"PeakLevel,omitempty"`
	// The Peak Volume. This parameter takes effect only when Method is set to dynamic. Unit: dB. Valid values: [-9, 0]. Default value: -1.
	//
	// example:
	//
	// -1
	TruePeak *string `json:"TruePeak,omitempty" xml:"TruePeak,omitempty"`
}

func (s AddTemplateResponseBodyTemplateAudioVolume) String() string {
	return dara.Prettify(s)
}

func (s AddTemplateResponseBodyTemplateAudioVolume) GoString() string {
	return s.String()
}

func (s *AddTemplateResponseBodyTemplateAudioVolume) GetIntegratedLoudnessTarget() *string {
	return s.IntegratedLoudnessTarget
}

func (s *AddTemplateResponseBodyTemplateAudioVolume) GetLevel() *string {
	return s.Level
}

func (s *AddTemplateResponseBodyTemplateAudioVolume) GetLoudnessRangeTarget() *string {
	return s.LoudnessRangeTarget
}

func (s *AddTemplateResponseBodyTemplateAudioVolume) GetMethod() *string {
	return s.Method
}

func (s *AddTemplateResponseBodyTemplateAudioVolume) GetPeakLevel() *string {
	return s.PeakLevel
}

func (s *AddTemplateResponseBodyTemplateAudioVolume) GetTruePeak() *string {
	return s.TruePeak
}

func (s *AddTemplateResponseBodyTemplateAudioVolume) SetIntegratedLoudnessTarget(v string) *AddTemplateResponseBodyTemplateAudioVolume {
	s.IntegratedLoudnessTarget = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateAudioVolume) SetLevel(v string) *AddTemplateResponseBodyTemplateAudioVolume {
	s.Level = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateAudioVolume) SetLoudnessRangeTarget(v string) *AddTemplateResponseBodyTemplateAudioVolume {
	s.LoudnessRangeTarget = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateAudioVolume) SetMethod(v string) *AddTemplateResponseBodyTemplateAudioVolume {
	s.Method = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateAudioVolume) SetPeakLevel(v string) *AddTemplateResponseBodyTemplateAudioVolume {
	s.PeakLevel = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateAudioVolume) SetTruePeak(v string) *AddTemplateResponseBodyTemplateAudioVolume {
	s.TruePeak = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateAudioVolume) Validate() error {
	return dara.Validate(s)
}

type AddTemplateResponseBodyTemplateContainer struct {
	// The container format.
	//
	// example:
	//
	// mp4
	Format *string `json:"Format,omitempty" xml:"Format,omitempty"`
}

func (s AddTemplateResponseBodyTemplateContainer) String() string {
	return dara.Prettify(s)
}

func (s AddTemplateResponseBodyTemplateContainer) GoString() string {
	return s.String()
}

func (s *AddTemplateResponseBodyTemplateContainer) GetFormat() *string {
	return s.Format
}

func (s *AddTemplateResponseBodyTemplateContainer) SetFormat(v string) *AddTemplateResponseBodyTemplateContainer {
	s.Format = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateContainer) Validate() error {
	return dara.Validate(s)
}

type AddTemplateResponseBodyTemplateMuxConfig struct {
	// The muxing configuration for GIF.
	Gif *AddTemplateResponseBodyTemplateMuxConfigGif `json:"Gif,omitempty" xml:"Gif,omitempty" type:"Struct"`
	// The segment configuration.
	Segment *AddTemplateResponseBodyTemplateMuxConfigSegment `json:"Segment,omitempty" xml:"Segment,omitempty" type:"Struct"`
	// The muxing configuration for WebP.
	Webp *AddTemplateResponseBodyTemplateMuxConfigWebp `json:"Webp,omitempty" xml:"Webp,omitempty" type:"Struct"`
}

func (s AddTemplateResponseBodyTemplateMuxConfig) String() string {
	return dara.Prettify(s)
}

func (s AddTemplateResponseBodyTemplateMuxConfig) GoString() string {
	return s.String()
}

func (s *AddTemplateResponseBodyTemplateMuxConfig) GetGif() *AddTemplateResponseBodyTemplateMuxConfigGif {
	return s.Gif
}

func (s *AddTemplateResponseBodyTemplateMuxConfig) GetSegment() *AddTemplateResponseBodyTemplateMuxConfigSegment {
	return s.Segment
}

func (s *AddTemplateResponseBodyTemplateMuxConfig) GetWebp() *AddTemplateResponseBodyTemplateMuxConfigWebp {
	return s.Webp
}

func (s *AddTemplateResponseBodyTemplateMuxConfig) SetGif(v *AddTemplateResponseBodyTemplateMuxConfigGif) *AddTemplateResponseBodyTemplateMuxConfig {
	s.Gif = v
	return s
}

func (s *AddTemplateResponseBodyTemplateMuxConfig) SetSegment(v *AddTemplateResponseBodyTemplateMuxConfigSegment) *AddTemplateResponseBodyTemplateMuxConfig {
	s.Segment = v
	return s
}

func (s *AddTemplateResponseBodyTemplateMuxConfig) SetWebp(v *AddTemplateResponseBodyTemplateMuxConfigWebp) *AddTemplateResponseBodyTemplateMuxConfig {
	s.Webp = v
	return s
}

func (s *AddTemplateResponseBodyTemplateMuxConfig) Validate() error {
	if s.Gif != nil {
		if err := s.Gif.Validate(); err != nil {
			return err
		}
	}
	if s.Segment != nil {
		if err := s.Segment.Validate(); err != nil {
			return err
		}
	}
	if s.Webp != nil {
		if err := s.Webp.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AddTemplateResponseBodyTemplateMuxConfigGif struct {
	// The color dithering method for the palette. Valid values: sierra and bayer.
	//
	// example:
	//
	// sierra
	DitherMode *string `json:"DitherMode,omitempty" xml:"DitherMode,omitempty"`
	// The pause duration of the last frame. Unit: centiseconds.
	//
	// example:
	//
	// 0
	FinalDelay *string `json:"FinalDelay,omitempty" xml:"FinalDelay,omitempty"`
	// Specifies whether to use a custom palette.
	//
	// example:
	//
	// false
	IsCustomPalette *string `json:"IsCustomPalette,omitempty" xml:"IsCustomPalette,omitempty"`
	// The number of loops.
	//
	// example:
	//
	// 0
	Loop *string `json:"Loop,omitempty" xml:"Loop,omitempty"`
}

func (s AddTemplateResponseBodyTemplateMuxConfigGif) String() string {
	return dara.Prettify(s)
}

func (s AddTemplateResponseBodyTemplateMuxConfigGif) GoString() string {
	return s.String()
}

func (s *AddTemplateResponseBodyTemplateMuxConfigGif) GetDitherMode() *string {
	return s.DitherMode
}

func (s *AddTemplateResponseBodyTemplateMuxConfigGif) GetFinalDelay() *string {
	return s.FinalDelay
}

func (s *AddTemplateResponseBodyTemplateMuxConfigGif) GetIsCustomPalette() *string {
	return s.IsCustomPalette
}

func (s *AddTemplateResponseBodyTemplateMuxConfigGif) GetLoop() *string {
	return s.Loop
}

func (s *AddTemplateResponseBodyTemplateMuxConfigGif) SetDitherMode(v string) *AddTemplateResponseBodyTemplateMuxConfigGif {
	s.DitherMode = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateMuxConfigGif) SetFinalDelay(v string) *AddTemplateResponseBodyTemplateMuxConfigGif {
	s.FinalDelay = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateMuxConfigGif) SetIsCustomPalette(v string) *AddTemplateResponseBodyTemplateMuxConfigGif {
	s.IsCustomPalette = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateMuxConfigGif) SetLoop(v string) *AddTemplateResponseBodyTemplateMuxConfigGif {
	s.Loop = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateMuxConfigGif) Validate() error {
	return dara.Validate(s)
}

type AddTemplateResponseBodyTemplateMuxConfigSegment struct {
	// The segment duration. Unit: seconds.
	//
	// example:
	//
	// 10
	Duration *string `json:"Duration,omitempty" xml:"Duration,omitempty"`
}

func (s AddTemplateResponseBodyTemplateMuxConfigSegment) String() string {
	return dara.Prettify(s)
}

func (s AddTemplateResponseBodyTemplateMuxConfigSegment) GoString() string {
	return s.String()
}

func (s *AddTemplateResponseBodyTemplateMuxConfigSegment) GetDuration() *string {
	return s.Duration
}

func (s *AddTemplateResponseBodyTemplateMuxConfigSegment) SetDuration(v string) *AddTemplateResponseBodyTemplateMuxConfigSegment {
	s.Duration = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateMuxConfigSegment) Validate() error {
	return dara.Validate(s)
}

type AddTemplateResponseBodyTemplateMuxConfigWebp struct {
	// The number of loops.
	//
	// example:
	//
	// 0
	Loop *string `json:"Loop,omitempty" xml:"Loop,omitempty"`
}

func (s AddTemplateResponseBodyTemplateMuxConfigWebp) String() string {
	return dara.Prettify(s)
}

func (s AddTemplateResponseBodyTemplateMuxConfigWebp) GoString() string {
	return s.String()
}

func (s *AddTemplateResponseBodyTemplateMuxConfigWebp) GetLoop() *string {
	return s.Loop
}

func (s *AddTemplateResponseBodyTemplateMuxConfigWebp) SetLoop(v string) *AddTemplateResponseBodyTemplateMuxConfigWebp {
	s.Loop = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateMuxConfigWebp) Validate() error {
	return dara.Validate(s)
}

type AddTemplateResponseBodyTemplateTransConfig struct {
	// The resolution adjustment method. Default value: **none**. Valid values:
	//
	// - **rescale**: stretches the video to fit the resolution.
	//
	// - **crop**: crops the video in batches.
	//
	// - **none**: makes no changes.
	//
	// example:
	//
	// rescale
	AdjDarMethod *string `json:"AdjDarMethod,omitempty" xml:"AdjDarMethod,omitempty"`
	// Specifies whether to check the audio bitrate. If the output audio bitrate is greater than the source audio bitrate, the output audio bitrate is considered equal to the source audio bitrate, and the specified audio bitrate parameter does not take effect. The priority of this parameter is lower than that of IsCheckAudioBitrateFail.
	//
	// - **true**: checks the audio bitrate.
	//
	// - **false**: does not check the audio bitrate.
	//
	// - Default value:
	//
	//     - false if the parameter is empty and the codec is different from that of the input source.
	//
	//     - true if the parameter is empty and the codec is the same as that of the input source.
	//
	// example:
	//
	// true
	IsCheckAudioBitrate *string `json:"IsCheckAudioBitrate,omitempty" xml:"IsCheckAudioBitrate,omitempty"`
	// Specifies whether to check the audio bitrate. If the output audio bitrate is greater than the source audio bitrate, the priority of this parameter is higher than that of **IsCheckAudioBitrate**.
	//
	// - **true**: skips transcoding.
	//
	// - **false**: does not check the audio bitrate.
	//
	// - Default value: **false**.
	//
	// example:
	//
	// true
	IsCheckAudioBitrateFail *string `json:"IsCheckAudioBitrateFail,omitempty" xml:"IsCheckAudioBitrateFail,omitempty"`
	// Specifies whether to check the resolution. If the output resolution is greater than the input resolution in width or height, the output resolution is set to the input resolution.
	//
	// - **true**: checks the resolution.
	//
	// - **false**: does not check the resolution.
	//
	// - Default value: **false**.
	//
	// example:
	//
	// true
	IsCheckReso *string `json:"IsCheckReso,omitempty" xml:"IsCheckReso,omitempty"`
	// Specifies whether to check the resolution. If the output resolution is greater than the input resolution in width or height, a transcoding failure is returned.
	//
	// - **true**: checks the resolution.
	//
	// - **false**: does not check the resolution.
	//
	// - Default value: **false**.
	//
	// example:
	//
	// true
	IsCheckResoFail *string `json:"IsCheckResoFail,omitempty" xml:"IsCheckResoFail,omitempty"`
	// Specifies whether to check the video bitrate. If the output video bitrate is greater than the input video bitrate, the output video bitrate is set to the input video bitrate.
	//
	// - **true**: checks the video bitrate.
	//
	// - **false**: does not check the video bitrate.
	//
	// - Default value: **false**.
	//
	// example:
	//
	// true
	IsCheckVideoBitrate *string `json:"IsCheckVideoBitrate,omitempty" xml:"IsCheckVideoBitrate,omitempty"`
	// Specifies whether to check the video bitrate. If the output video bitrate is greater than the source video bitrate, the priority of this parameter is higher than that of IsCheckVideoBitrate.
	//
	// - **true**: skips transcoding.
	//
	// - **false**: does not check the video bitrate.
	//
	// - Default value: **false**.
	//
	// example:
	//
	// true
	IsCheckVideoBitrateFail *string `json:"IsCheckVideoBitrateFail,omitempty" xml:"IsCheckVideoBitrateFail,omitempty"`
	// The transcoding mode. Valid values:
	//
	// - **onepass**
	//
	// - **twopass**
	//
	// - **CBR**
	//
	// - Default value: **onepass**
	//
	// example:
	//
	// onepass
	TransMode *string `json:"TransMode,omitempty" xml:"TransMode,omitempty"`
}

func (s AddTemplateResponseBodyTemplateTransConfig) String() string {
	return dara.Prettify(s)
}

func (s AddTemplateResponseBodyTemplateTransConfig) GoString() string {
	return s.String()
}

func (s *AddTemplateResponseBodyTemplateTransConfig) GetAdjDarMethod() *string {
	return s.AdjDarMethod
}

func (s *AddTemplateResponseBodyTemplateTransConfig) GetIsCheckAudioBitrate() *string {
	return s.IsCheckAudioBitrate
}

func (s *AddTemplateResponseBodyTemplateTransConfig) GetIsCheckAudioBitrateFail() *string {
	return s.IsCheckAudioBitrateFail
}

func (s *AddTemplateResponseBodyTemplateTransConfig) GetIsCheckReso() *string {
	return s.IsCheckReso
}

func (s *AddTemplateResponseBodyTemplateTransConfig) GetIsCheckResoFail() *string {
	return s.IsCheckResoFail
}

func (s *AddTemplateResponseBodyTemplateTransConfig) GetIsCheckVideoBitrate() *string {
	return s.IsCheckVideoBitrate
}

func (s *AddTemplateResponseBodyTemplateTransConfig) GetIsCheckVideoBitrateFail() *string {
	return s.IsCheckVideoBitrateFail
}

func (s *AddTemplateResponseBodyTemplateTransConfig) GetTransMode() *string {
	return s.TransMode
}

func (s *AddTemplateResponseBodyTemplateTransConfig) SetAdjDarMethod(v string) *AddTemplateResponseBodyTemplateTransConfig {
	s.AdjDarMethod = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateTransConfig) SetIsCheckAudioBitrate(v string) *AddTemplateResponseBodyTemplateTransConfig {
	s.IsCheckAudioBitrate = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateTransConfig) SetIsCheckAudioBitrateFail(v string) *AddTemplateResponseBodyTemplateTransConfig {
	s.IsCheckAudioBitrateFail = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateTransConfig) SetIsCheckReso(v string) *AddTemplateResponseBodyTemplateTransConfig {
	s.IsCheckReso = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateTransConfig) SetIsCheckResoFail(v string) *AddTemplateResponseBodyTemplateTransConfig {
	s.IsCheckResoFail = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateTransConfig) SetIsCheckVideoBitrate(v string) *AddTemplateResponseBodyTemplateTransConfig {
	s.IsCheckVideoBitrate = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateTransConfig) SetIsCheckVideoBitrateFail(v string) *AddTemplateResponseBodyTemplateTransConfig {
	s.IsCheckVideoBitrateFail = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateTransConfig) SetTransMode(v string) *AddTemplateResponseBodyTemplateTransConfig {
	s.TransMode = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateTransConfig) Validate() error {
	return dara.Validate(s)
}

type AddTemplateResponseBodyTemplateVideo struct {
	// The bitrate of the output file. Unit: Kbps.
	//
	// example:
	//
	// 500
	Bitrate *string `json:"Bitrate,omitempty" xml:"Bitrate,omitempty"`
	// The video bitrate range.
	BitrateBnd *AddTemplateResponseBodyTemplateVideoBitrateBnd `json:"BitrateBnd,omitempty" xml:"BitrateBnd,omitempty" type:"Struct"`
	// The buffer size.
	//
	// - Default value: **6000**.
	//
	// - Unit: KB.
	//
	// example:
	//
	// 6000
	Bufsize *string `json:"Bufsize,omitempty" xml:"Bufsize,omitempty"`
	// The codec format. Valid values: H.264, H.265, GIF, and WEBP. Default value: **H.264**.
	//
	// example:
	//
	// H.264
	Codec *string `json:"Codec,omitempty" xml:"Codec,omitempty"`
	// The constant rate factor (CRF) for bitrate and quality control. Default value: When the encoding format is H.264, the default value is **23**. When the encoding format is H.265, the default value is **26**.
	//
	// > If Crf is set, the Bitrate Settings become invalid.
	//
	// example:
	//
	// 15
	Crf *string `json:"Crf,omitempty" xml:"Crf,omitempty"`
	// The video cropping configuration. Two methods are supported:
	//
	// - **Automatic detection and cropping of black bars**: Set the value to border.
	//
	// - **Custom cropping**: Specify custom parameters for cropping. Parameter format: width:height:left:top. Example: 1280:800:0:140.
	//
	// example:
	//
	// border
	Crop *string `json:"Crop,omitempty" xml:"Crop,omitempty"`
	// The video quality control level.
	//
	// example:
	//
	// 10
	Degrain *string `json:"Degrain,omitempty" xml:"Degrain,omitempty"`
	// The frame rate. Default value: the frame rate of the input file. If the frame rate of the input file exceeds 60, the value 60 is used. Unit: FPS.
	//
	// example:
	//
	// 25
	Fps *string `json:"Fps,omitempty" xml:"Fps,omitempty"`
	// The maximum time interval or maximum number of frames between keyframes. When specifying the maximum time interval, the unit must be seconds. When specifying the maximum number of frames, no unit is required. Default value: **10s**.
	//
	// example:
	//
	// 10s
	Gop *string `json:"Gop,omitempty" xml:"Gop,omitempty"`
	// Specifies whether to enable the HDR to SDR conversion feature. When enabled, HDR videos are converted to SDR.
	//
	// example:
	//
	// true
	Hdr2sdr *string `json:"Hdr2sdr,omitempty" xml:"Hdr2sdr,omitempty"`
	// The video height.
	//
	// - Unit: pixels.
	//
	// - Default value: **the original video height**.
	//
	// example:
	//
	// 800
	Height *string `json:"Height,omitempty" xml:"Height,omitempty"`
	// Specifies whether to enable adaptive landscape and portrait mode (long and short side mode). Default value: **false**. Valid values:
	//
	// - **true**: enables adaptive landscape and portrait mode.
	//
	// - **false**: disables adaptive landscape and portrait mode.
	//
	// > The width of the transcoded output corresponds to the long side of the input video (the height for portrait videos), and the height corresponds to the short side of the input video (the width for portrait videos).
	//
	// example:
	//
	// false
	LongShortMode *string `json:"LongShortMode,omitempty" xml:"LongShortMode,omitempty"`
	// The maximum frame rate.
	//
	// example:
	//
	// 60
	MaxFps *string `json:"MaxFps,omitempty" xml:"MaxFps,omitempty"`
	// The peak video bitrate. Unit: Kbps.
	//
	// example:
	//
	// 500
	Maxrate *string `json:"Maxrate,omitempty" xml:"Maxrate,omitempty"`
	// The Narrowband HD configuration parameters.
	NarrowBand *AddTemplateResponseBodyTemplateVideoNarrowBand `json:"NarrowBand,omitempty" xml:"NarrowBand,omitempty" type:"Struct"`
	// The video padding configuration. Parameter format: width:height:left:top.
	//
	// example:
	//
	// 1280:800:0:140
	Pad *string `json:"Pad,omitempty" xml:"Pad,omitempty"`
	// The video pixel format. Valid values include standard pixel formats such as yuv420p and yuvj420p. Default value: **yuv420p*	- or **the original pixel format**.
	//
	// example:
	//
	// yuv420p
	PixFmt *string `json:"PixFmt,omitempty" xml:"PixFmt,omitempty"`
	// The video algorithm preset. Default value: **medium**. Valid values:
	//
	// - **veryfast**: ultra-fast
	//
	// - **fast**: fast
	//
	// - **medium**: medium
	//
	// - **slow**: slow
	//
	// - **slower**: ultra-slow
	//
	// > This parameter is supported only by H.264.
	//
	// example:
	//
	// fast
	Preset *string `json:"Preset,omitempty" xml:"Preset,omitempty"`
	// The encoding profile.
	//
	// - **baseline**: suitable for mobile devices.
	//
	// - **main**: suitable for standard-definition devices.
	//
	// - **high**: suitable for high resolution devices.
	//
	// - Default value: **high**.
	//
	// Best Practices: If you have multiple resolutions, set the lowest resolution to baseline to ensure playback on low-end devices. Set other resolutions to main or high.
	//
	// > This parameter is supported only by H.264.
	//
	// example:
	//
	// high
	Profile *string `json:"Profile,omitempty" xml:"Profile,omitempty"`
	// The strength of the independent denoising algorithm.
	//
	// example:
	//
	// 1
	Qscale *string `json:"Qscale,omitempty" xml:"Qscale,omitempty"`
	// Specifies whether to remove the video stream.
	//
	// - **true**: removes the video stream.
	//
	// - **false**: retains the video stream.
	//
	// - Default value: **false**.
	//
	// example:
	//
	// false
	Remove *string `json:"Remove,omitempty" xml:"Remove,omitempty"`
	// The priority of resolution adjustment.
	//
	// example:
	//
	// 0
	ResoPriority *string `json:"ResoPriority,omitempty" xml:"ResoPriority,omitempty"`
	// The scan mode. Valid values:
	//
	// - **interlaced**: interlaced scanning
	//
	// - **progressive**: progressive scanning
	//
	// example:
	//
	// interlaced
	ScanMode *string `json:"ScanMode,omitempty" xml:"ScanMode,omitempty"`
	// The video width.
	//
	// - Default value: **the original video width**.
	//
	// - Unit: pixels.
	//
	// example:
	//
	// 256
	Width *string `json:"Width,omitempty" xml:"Width,omitempty"`
}

func (s AddTemplateResponseBodyTemplateVideo) String() string {
	return dara.Prettify(s)
}

func (s AddTemplateResponseBodyTemplateVideo) GoString() string {
	return s.String()
}

func (s *AddTemplateResponseBodyTemplateVideo) GetBitrate() *string {
	return s.Bitrate
}

func (s *AddTemplateResponseBodyTemplateVideo) GetBitrateBnd() *AddTemplateResponseBodyTemplateVideoBitrateBnd {
	return s.BitrateBnd
}

func (s *AddTemplateResponseBodyTemplateVideo) GetBufsize() *string {
	return s.Bufsize
}

func (s *AddTemplateResponseBodyTemplateVideo) GetCodec() *string {
	return s.Codec
}

func (s *AddTemplateResponseBodyTemplateVideo) GetCrf() *string {
	return s.Crf
}

func (s *AddTemplateResponseBodyTemplateVideo) GetCrop() *string {
	return s.Crop
}

func (s *AddTemplateResponseBodyTemplateVideo) GetDegrain() *string {
	return s.Degrain
}

func (s *AddTemplateResponseBodyTemplateVideo) GetFps() *string {
	return s.Fps
}

func (s *AddTemplateResponseBodyTemplateVideo) GetGop() *string {
	return s.Gop
}

func (s *AddTemplateResponseBodyTemplateVideo) GetHdr2sdr() *string {
	return s.Hdr2sdr
}

func (s *AddTemplateResponseBodyTemplateVideo) GetHeight() *string {
	return s.Height
}

func (s *AddTemplateResponseBodyTemplateVideo) GetLongShortMode() *string {
	return s.LongShortMode
}

func (s *AddTemplateResponseBodyTemplateVideo) GetMaxFps() *string {
	return s.MaxFps
}

func (s *AddTemplateResponseBodyTemplateVideo) GetMaxrate() *string {
	return s.Maxrate
}

func (s *AddTemplateResponseBodyTemplateVideo) GetNarrowBand() *AddTemplateResponseBodyTemplateVideoNarrowBand {
	return s.NarrowBand
}

func (s *AddTemplateResponseBodyTemplateVideo) GetPad() *string {
	return s.Pad
}

func (s *AddTemplateResponseBodyTemplateVideo) GetPixFmt() *string {
	return s.PixFmt
}

func (s *AddTemplateResponseBodyTemplateVideo) GetPreset() *string {
	return s.Preset
}

func (s *AddTemplateResponseBodyTemplateVideo) GetProfile() *string {
	return s.Profile
}

func (s *AddTemplateResponseBodyTemplateVideo) GetQscale() *string {
	return s.Qscale
}

func (s *AddTemplateResponseBodyTemplateVideo) GetRemove() *string {
	return s.Remove
}

func (s *AddTemplateResponseBodyTemplateVideo) GetResoPriority() *string {
	return s.ResoPriority
}

func (s *AddTemplateResponseBodyTemplateVideo) GetScanMode() *string {
	return s.ScanMode
}

func (s *AddTemplateResponseBodyTemplateVideo) GetWidth() *string {
	return s.Width
}

func (s *AddTemplateResponseBodyTemplateVideo) SetBitrate(v string) *AddTemplateResponseBodyTemplateVideo {
	s.Bitrate = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetBitrateBnd(v *AddTemplateResponseBodyTemplateVideoBitrateBnd) *AddTemplateResponseBodyTemplateVideo {
	s.BitrateBnd = v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetBufsize(v string) *AddTemplateResponseBodyTemplateVideo {
	s.Bufsize = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetCodec(v string) *AddTemplateResponseBodyTemplateVideo {
	s.Codec = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetCrf(v string) *AddTemplateResponseBodyTemplateVideo {
	s.Crf = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetCrop(v string) *AddTemplateResponseBodyTemplateVideo {
	s.Crop = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetDegrain(v string) *AddTemplateResponseBodyTemplateVideo {
	s.Degrain = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetFps(v string) *AddTemplateResponseBodyTemplateVideo {
	s.Fps = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetGop(v string) *AddTemplateResponseBodyTemplateVideo {
	s.Gop = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetHdr2sdr(v string) *AddTemplateResponseBodyTemplateVideo {
	s.Hdr2sdr = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetHeight(v string) *AddTemplateResponseBodyTemplateVideo {
	s.Height = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetLongShortMode(v string) *AddTemplateResponseBodyTemplateVideo {
	s.LongShortMode = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetMaxFps(v string) *AddTemplateResponseBodyTemplateVideo {
	s.MaxFps = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetMaxrate(v string) *AddTemplateResponseBodyTemplateVideo {
	s.Maxrate = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetNarrowBand(v *AddTemplateResponseBodyTemplateVideoNarrowBand) *AddTemplateResponseBodyTemplateVideo {
	s.NarrowBand = v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetPad(v string) *AddTemplateResponseBodyTemplateVideo {
	s.Pad = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetPixFmt(v string) *AddTemplateResponseBodyTemplateVideo {
	s.PixFmt = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetPreset(v string) *AddTemplateResponseBodyTemplateVideo {
	s.Preset = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetProfile(v string) *AddTemplateResponseBodyTemplateVideo {
	s.Profile = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetQscale(v string) *AddTemplateResponseBodyTemplateVideo {
	s.Qscale = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetRemove(v string) *AddTemplateResponseBodyTemplateVideo {
	s.Remove = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetResoPriority(v string) *AddTemplateResponseBodyTemplateVideo {
	s.ResoPriority = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetScanMode(v string) *AddTemplateResponseBodyTemplateVideo {
	s.ScanMode = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) SetWidth(v string) *AddTemplateResponseBodyTemplateVideo {
	s.Width = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideo) Validate() error {
	if s.BitrateBnd != nil {
		if err := s.BitrateBnd.Validate(); err != nil {
			return err
		}
	}
	if s.NarrowBand != nil {
		if err := s.NarrowBand.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AddTemplateResponseBodyTemplateVideoBitrateBnd struct {
	// The maximum bitrate.
	//
	// example:
	//
	// 1500
	Max *string `json:"Max,omitempty" xml:"Max,omitempty"`
	// The minimum bitrate.
	//
	// example:
	//
	// 800
	Min *string `json:"Min,omitempty" xml:"Min,omitempty"`
}

func (s AddTemplateResponseBodyTemplateVideoBitrateBnd) String() string {
	return dara.Prettify(s)
}

func (s AddTemplateResponseBodyTemplateVideoBitrateBnd) GoString() string {
	return s.String()
}

func (s *AddTemplateResponseBodyTemplateVideoBitrateBnd) GetMax() *string {
	return s.Max
}

func (s *AddTemplateResponseBodyTemplateVideoBitrateBnd) GetMin() *string {
	return s.Min
}

func (s *AddTemplateResponseBodyTemplateVideoBitrateBnd) SetMax(v string) *AddTemplateResponseBodyTemplateVideoBitrateBnd {
	s.Max = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideoBitrateBnd) SetMin(v string) *AddTemplateResponseBodyTemplateVideoBitrateBnd {
	s.Min = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideoBitrateBnd) Validate() error {
	return dara.Validate(s)
}

type AddTemplateResponseBodyTemplateVideoNarrowBand struct {
	// The upper limit of the dynamic bitrate. After this parameter is set, the average bitrate falls within the range of (0, 1000000].
	//
	// example:
	//
	// 3000
	Abrmax *float32 `json:"Abrmax,omitempty" xml:"Abrmax,omitempty"`
	// The maximum multiplier for the upper bitrate limit. After this parameter is set, abrmax does not exceed x times the bitrate of the source video. Valid values: (0, 1.0].
	//
	// example:
	//
	// 1.0
	MaxAbrRatio *float32 `json:"MaxAbrRatio,omitempty" xml:"MaxAbrRatio,omitempty"`
	// The Narrowband HD version. Valid value: 1.0.
	//
	// example:
	//
	// 1.0
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s AddTemplateResponseBodyTemplateVideoNarrowBand) String() string {
	return dara.Prettify(s)
}

func (s AddTemplateResponseBodyTemplateVideoNarrowBand) GoString() string {
	return s.String()
}

func (s *AddTemplateResponseBodyTemplateVideoNarrowBand) GetAbrmax() *float32 {
	return s.Abrmax
}

func (s *AddTemplateResponseBodyTemplateVideoNarrowBand) GetMaxAbrRatio() *float32 {
	return s.MaxAbrRatio
}

func (s *AddTemplateResponseBodyTemplateVideoNarrowBand) GetVersion() *string {
	return s.Version
}

func (s *AddTemplateResponseBodyTemplateVideoNarrowBand) SetAbrmax(v float32) *AddTemplateResponseBodyTemplateVideoNarrowBand {
	s.Abrmax = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideoNarrowBand) SetMaxAbrRatio(v float32) *AddTemplateResponseBodyTemplateVideoNarrowBand {
	s.MaxAbrRatio = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideoNarrowBand) SetVersion(v string) *AddTemplateResponseBodyTemplateVideoNarrowBand {
	s.Version = &v
	return s
}

func (s *AddTemplateResponseBodyTemplateVideoNarrowBand) Validate() error {
	return dara.Validate(s)
}
