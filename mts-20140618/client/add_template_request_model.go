// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAudio(v string) *AddTemplateRequest
	GetAudio() *string
	SetContainer(v string) *AddTemplateRequest
	GetContainer() *string
	SetMuxConfig(v string) *AddTemplateRequest
	GetMuxConfig() *string
	SetName(v string) *AddTemplateRequest
	GetName() *string
	SetOwnerAccount(v string) *AddTemplateRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *AddTemplateRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *AddTemplateRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *AddTemplateRequest
	GetResourceOwnerId() *int64
	SetTransConfig(v string) *AddTemplateRequest
	GetTransConfig() *string
	SetVideo(v string) *AddTemplateRequest
	GetVideo() *string
}

type AddTemplateRequest struct {
	// The audio stream configurations. The value is a JSON object. For more information, see [Audio details](https://help.aliyun.com/document_detail/29253.html).
	//
	// > If you do not configure the Audio parameter, the transcoded output does not include the audio stream. To retain the audio stream, you must configure this parameter.
	//
	// example:
	//
	// {"Codec":"H.264","Samplerate":"44100","Bitrate":"500","Channels":"2"}
	Audio *string `json:"Audio,omitempty" xml:"Audio,omitempty"`
	// The container. The value is a JSON object that contains the Format parameter, which specifies the container format. If you do not configure the Container parameter, the default output format is MP4. To use other formats, you must configure this parameter. For more information, see [Container details](https://help.aliyun.com/document_detail/29253.html).
	//
	// - Default value: MP4.
	//
	// - Video transcoding supports FLV, MP4, HLS (M3U8+TS), and MPEG-DASH (MPD+fMP4).
	//
	// > If the container format is FLV, the video codec cannot be set to H.265.
	//
	// - Audio transcoding supports MP3, MP4, OGG, FLAC, and M4A.
	//
	// - Images support GIF and WebP.
	//
	// > If the container format is GIF, the video codec can only be set to GIF. If the container format is WebP, the video codec can only be set to WebP.
	//
	// example:
	//
	// {"Format":"mp4"}
	Container *string `json:"Container,omitempty" xml:"Container,omitempty"`
	// The segment configurations. The value is a JSON object. For more information, see [MuxConfig details](https://help.aliyun.com/document_detail/29253.html). If you do not configure the MuxConfig parameter, the transcoded output is not segmented. To segment the output, you must configure this parameter.
	//
	// example:
	//
	// {"Segment":{"Duration":"10"}}
	MuxConfig *string `json:"MuxConfig,omitempty" xml:"MuxConfig,omitempty"`
	// The name of the template. The maximum length is 128 bytes.
	//
	// This parameter is required.
	//
	// example:
	//
	// mps-example
	Name                 *string `json:"Name,omitempty" xml:"Name,omitempty"`
	OwnerAccount         *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The general transcoding configurations. The value is a JSON object. For more information, see [TransConfig details](https://help.aliyun.com/document_detail/29253.html). If you do not configure the TransConfig parameter, all transcoding configurations use default values. If the default values do not meet your transcoding requirements, you must configure this parameter as needed.
	//
	// example:
	//
	// {"TransMode":"onepass"}
	TransConfig *string `json:"TransConfig,omitempty" xml:"TransConfig,omitempty"`
	// The video stream configurations. The value is a JSON object. For more information, see [Video details](https://help.aliyun.com/document_detail/29253.html).
	//
	// > If you do not configure the Video parameter, the transcoded output does not include the video stream. To retain the video stream, you must configure this parameter.
	//
	// example:
	//
	// {"Codec":"H.264","Profile":"high","Bitrate":"500","Crf":"15","Width":"256","Height":"800","Fps":"25","Gop":"10s"}
	Video *string `json:"Video,omitempty" xml:"Video,omitempty"`
}

func (s AddTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s AddTemplateRequest) GoString() string {
	return s.String()
}

func (s *AddTemplateRequest) GetAudio() *string {
	return s.Audio
}

func (s *AddTemplateRequest) GetContainer() *string {
	return s.Container
}

func (s *AddTemplateRequest) GetMuxConfig() *string {
	return s.MuxConfig
}

func (s *AddTemplateRequest) GetName() *string {
	return s.Name
}

func (s *AddTemplateRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *AddTemplateRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *AddTemplateRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *AddTemplateRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *AddTemplateRequest) GetTransConfig() *string {
	return s.TransConfig
}

func (s *AddTemplateRequest) GetVideo() *string {
	return s.Video
}

func (s *AddTemplateRequest) SetAudio(v string) *AddTemplateRequest {
	s.Audio = &v
	return s
}

func (s *AddTemplateRequest) SetContainer(v string) *AddTemplateRequest {
	s.Container = &v
	return s
}

func (s *AddTemplateRequest) SetMuxConfig(v string) *AddTemplateRequest {
	s.MuxConfig = &v
	return s
}

func (s *AddTemplateRequest) SetName(v string) *AddTemplateRequest {
	s.Name = &v
	return s
}

func (s *AddTemplateRequest) SetOwnerAccount(v string) *AddTemplateRequest {
	s.OwnerAccount = &v
	return s
}

func (s *AddTemplateRequest) SetOwnerId(v int64) *AddTemplateRequest {
	s.OwnerId = &v
	return s
}

func (s *AddTemplateRequest) SetResourceOwnerAccount(v string) *AddTemplateRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *AddTemplateRequest) SetResourceOwnerId(v int64) *AddTemplateRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *AddTemplateRequest) SetTransConfig(v string) *AddTemplateRequest {
	s.TransConfig = &v
	return s
}

func (s *AddTemplateRequest) SetVideo(v string) *AddTemplateRequest {
	s.Video = &v
	return s
}

func (s *AddTemplateRequest) Validate() error {
	return dara.Validate(s)
}
