// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMediaConvertTemplateGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *GetMediaConvertTemplateGroupResponseBody
	GetRequestId() *string
	SetTranscodeTemplateGroup(v *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) *GetMediaConvertTemplateGroupResponseBody
	GetTranscodeTemplateGroup() *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup
}

type GetMediaConvertTemplateGroupResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 25818875-5F78-4AF6-D7393642CA58****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The transcoding template group information.
	TranscodeTemplateGroup *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup `json:"TranscodeTemplateGroup,omitempty" xml:"TranscodeTemplateGroup,omitempty" type:"Struct"`
}

func (s GetMediaConvertTemplateGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMediaConvertTemplateGroupResponseBody) GoString() string {
	return s.String()
}

func (s *GetMediaConvertTemplateGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMediaConvertTemplateGroupResponseBody) GetTranscodeTemplateGroup() *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup {
	return s.TranscodeTemplateGroup
}

func (s *GetMediaConvertTemplateGroupResponseBody) SetRequestId(v string) *GetMediaConvertTemplateGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBody) SetTranscodeTemplateGroup(v *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) *GetMediaConvertTemplateGroupResponseBody {
	s.TranscodeTemplateGroup = v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBody) Validate() error {
	if s.TranscodeTemplateGroup != nil {
		if err := s.TranscodeTemplateGroup.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup struct {
	// The application ID. Default value: **app-1000000**. For more information, see [Multi-application](https://help.aliyun.com/document_detail/113600.html).
	//
	// example:
	//
	// app-****
	AppId *string `json:"AppId,omitempty" xml:"AppId,omitempty"`
	// The creation time. The time follows the yyyy-MM-ddTHH:mm:ssZ format and is in UTC.
	//
	// example:
	//
	// 2026-04-10T08:00:00Z
	CreationTime *string `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	// The group-level configuration.
	//
	// example:
	//
	// {"AutoStreamName":"{RunId}_master"}
	GroupConfig *string `json:"GroupConfig,omitempty" xml:"GroupConfig,omitempty"`
	// The modification time. The time follows the yyyy-MM-ddTHH:mm:ssZ format and is in UTC.
	//
	// example:
	//
	// 2026-04-10T08:00:00Z
	ModifyTime *string `json:"ModifyTime,omitempty" xml:"ModifyTime,omitempty"`
	// The name of the transcoding template group.
	//
	// example:
	//
	// mcTemplateGroup
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The type of the template group, which is determined by the purpose of the first template in the group. Valid values:
	//
	// - **Normal**: regular transcoding template group
	//
	// - **VideoPackage**: video packaging template group
	//
	// example:
	//
	// Normal
	TemplateType *string `json:"TemplateType,omitempty" xml:"TemplateType,omitempty"`
	// The ID of the transcoding template group.
	//
	// example:
	//
	// 4c71a339fe52b4fa6f4527****
	TranscodeTemplateGroupId *string `json:"TranscodeTemplateGroupId,omitempty" xml:"TranscodeTemplateGroupId,omitempty"`
	// The list of transcoding template configurations.
	TranscodeTemplateList []*GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList `json:"TranscodeTemplateList,omitempty" xml:"TranscodeTemplateList,omitempty" type:"Repeated"`
}

func (s GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) String() string {
	return dara.Prettify(s)
}

func (s GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) GoString() string {
	return s.String()
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) GetAppId() *string {
	return s.AppId
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) GetCreationTime() *string {
	return s.CreationTime
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) GetGroupConfig() *string {
	return s.GroupConfig
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) GetModifyTime() *string {
	return s.ModifyTime
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) GetName() *string {
	return s.Name
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) GetTemplateType() *string {
	return s.TemplateType
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) GetTranscodeTemplateGroupId() *string {
	return s.TranscodeTemplateGroupId
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) GetTranscodeTemplateList() []*GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList {
	return s.TranscodeTemplateList
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) SetAppId(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup {
	s.AppId = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) SetCreationTime(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup {
	s.CreationTime = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) SetGroupConfig(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup {
	s.GroupConfig = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) SetModifyTime(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup {
	s.ModifyTime = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) SetName(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup {
	s.Name = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) SetTemplateType(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup {
	s.TemplateType = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) SetTranscodeTemplateGroupId(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup {
	s.TranscodeTemplateGroupId = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) SetTranscodeTemplateList(v []*GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup {
	s.TranscodeTemplateList = v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroup) Validate() error {
	if s.TranscodeTemplateList != nil {
		for _, item := range s.TranscodeTemplateList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList struct {
	// The transcoding parameters for the audio stream. The value is a JSON string that includes parameters such as Codec (default value: AAC), Bitrate, Samplerate, and Channels.
	//
	// example:
	//
	// {"Codec":"AAC","Bitrate":"128","Samplerate":"44100"}
	Audio *string `json:"Audio,omitempty" xml:"Audio,omitempty"`
	// The container format configuration. The value is a JSON string that contains the Format parameter. Valid values of Format: mp4, m3u8, and mpd.
	//
	// example:
	//
	// {"Format":"m3u8"}
	Container *string `json:"Container,omitempty" xml:"Container,omitempty"`
	// The definition identifier.
	//
	// example:
	//
	// HD
	Definition *string `json:"Definition,omitempty" xml:"Definition,omitempty"`
	// The encryption configuration. The value is a JSON string that includes parameters such as EncryptType and EncryptConfig.
	//
	// example:
	//
	// {"EncryptType":"Private"}
	EncryptSetting *string `json:"EncryptSetting,omitempty" xml:"EncryptSetting,omitempty"`
	// The muxing parameters. The value is a JSON string. When you generate an M3U8 file, you can set the segment duration by using the Segment.Duration parameter.
	//
	// example:
	//
	// {"Segment":{"Duration":"10"}}
	MuxConfig *string `json:"MuxConfig,omitempty" xml:"MuxConfig,omitempty"`
	// The packaging configuration. The value is a JSON string that is used for video and subtitle packaging templates and includes parameters such as PackageType.
	//
	// example:
	//
	// {"PackageType":"HLSPackage"}
	PackageSetting *string `json:"PackageSetting,omitempty" xml:"PackageSetting,omitempty"`
	// The list of subtitle configurations. The value is an array of JSON strings.
	//
	// example:
	//
	// [{"Language":"eng"}]
	SubtitleList *string `json:"SubtitleList,omitempty" xml:"SubtitleList,omitempty"`
	// The name of the transcoding template.
	//
	// example:
	//
	// hd-720p
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
	// The general transcoding configuration. The value is a JSON string that includes parameters such as TransMode.
	//
	// example:
	//
	// {"TransMode":"ONE"}
	TransConfig *string `json:"TransConfig,omitempty" xml:"TransConfig,omitempty"`
	// The ID of the transcoding template.
	//
	// example:
	//
	// 4c71a339fe52b4fa6f4527****
	TranscodeTemplateId *string `json:"TranscodeTemplateId,omitempty" xml:"TranscodeTemplateId,omitempty"`
	// The template type. Valid values: **Normal**: regular transcoding template. **VideoPackage**: video packaging template. **SubtitlePackage**: subtitle packaging template.
	//
	// example:
	//
	// Normal
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The transcoding parameters for the video stream. The value is a JSON string that includes parameters such as Codec (default value: H.264), Bitrate, Width, Height, and Fps.
	//
	// example:
	//
	// {"Codec":"H.264","Bitrate":"2000","Width":"1280","Height":"720"}
	Video *string `json:"Video,omitempty" xml:"Video,omitempty"`
	// The list of watermark template IDs.
	WatermarkIds []*string `json:"WatermarkIds,omitempty" xml:"WatermarkIds,omitempty" type:"Repeated"`
}

func (s GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) String() string {
	return dara.Prettify(s)
}

func (s GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) GoString() string {
	return s.String()
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) GetAudio() *string {
	return s.Audio
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) GetContainer() *string {
	return s.Container
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) GetDefinition() *string {
	return s.Definition
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) GetEncryptSetting() *string {
	return s.EncryptSetting
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) GetMuxConfig() *string {
	return s.MuxConfig
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) GetPackageSetting() *string {
	return s.PackageSetting
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) GetSubtitleList() *string {
	return s.SubtitleList
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) GetTemplateName() *string {
	return s.TemplateName
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) GetTransConfig() *string {
	return s.TransConfig
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) GetTranscodeTemplateId() *string {
	return s.TranscodeTemplateId
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) GetType() *string {
	return s.Type
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) GetVideo() *string {
	return s.Video
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) GetWatermarkIds() []*string {
	return s.WatermarkIds
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) SetAudio(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList {
	s.Audio = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) SetContainer(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList {
	s.Container = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) SetDefinition(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList {
	s.Definition = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) SetEncryptSetting(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList {
	s.EncryptSetting = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) SetMuxConfig(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList {
	s.MuxConfig = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) SetPackageSetting(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList {
	s.PackageSetting = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) SetSubtitleList(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList {
	s.SubtitleList = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) SetTemplateName(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList {
	s.TemplateName = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) SetTransConfig(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList {
	s.TransConfig = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) SetTranscodeTemplateId(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList {
	s.TranscodeTemplateId = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) SetType(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList {
	s.Type = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) SetVideo(v string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList {
	s.Video = &v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) SetWatermarkIds(v []*string) *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList {
	s.WatermarkIds = v
	return s
}

func (s *GetMediaConvertTemplateGroupResponseBodyTranscodeTemplateGroupTranscodeTemplateList) Validate() error {
	return dara.Validate(s)
}
