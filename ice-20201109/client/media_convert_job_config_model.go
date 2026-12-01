// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMediaConvertJobConfig interface {
	dara.Model
	String() string
	GoString() string
	SetInputs(v []*MediaConvertJobConfigInputs) *MediaConvertJobConfig
	GetInputs() []*MediaConvertJobConfigInputs
	SetJobName(v string) *MediaConvertJobConfig
	GetJobName() *string
	SetOutputGroups(v []*MediaConvertJobConfigOutputGroups) *MediaConvertJobConfig
	GetOutputGroups() []*MediaConvertJobConfigOutputGroups
}

type MediaConvertJobConfig struct {
	// The list of inputs for the transcoding job.
	Inputs []*MediaConvertJobConfigInputs `json:"Inputs,omitempty" xml:"Inputs,omitempty" type:"Repeated"`
	// The job name.
	//
	// - The maximum length is 64 bytes.
	//
	// example:
	//
	// Name
	JobName *string `json:"JobName,omitempty" xml:"JobName,omitempty"`
	// The list of output group configurations for the transcoding job.
	OutputGroups []*MediaConvertJobConfigOutputGroups `json:"OutputGroups,omitempty" xml:"OutputGroups,omitempty" type:"Repeated"`
}

func (s MediaConvertJobConfig) String() string {
	return dara.Prettify(s)
}

func (s MediaConvertJobConfig) GoString() string {
	return s.String()
}

func (s *MediaConvertJobConfig) GetInputs() []*MediaConvertJobConfigInputs {
	return s.Inputs
}

func (s *MediaConvertJobConfig) GetJobName() *string {
	return s.JobName
}

func (s *MediaConvertJobConfig) GetOutputGroups() []*MediaConvertJobConfigOutputGroups {
	return s.OutputGroups
}

func (s *MediaConvertJobConfig) SetInputs(v []*MediaConvertJobConfigInputs) *MediaConvertJobConfig {
	s.Inputs = v
	return s
}

func (s *MediaConvertJobConfig) SetJobName(v string) *MediaConvertJobConfig {
	s.JobName = &v
	return s
}

func (s *MediaConvertJobConfig) SetOutputGroups(v []*MediaConvertJobConfigOutputGroups) *MediaConvertJobConfig {
	s.OutputGroups = v
	return s
}

func (s *MediaConvertJobConfig) Validate() error {
	if s.Inputs != nil {
		for _, item := range s.Inputs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.OutputGroups != nil {
		for _, item := range s.OutputGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type MediaConvertJobConfigInputs struct {
	// The input file.
	InputFile *MediaConvertJobConfigInputsInputFile `json:"InputFile,omitempty" xml:"InputFile,omitempty" type:"Struct"`
	// The name of the input file. This name can be referenced when InputRef is used in Output.
	//
	// example:
	//
	// InputVideo
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s MediaConvertJobConfigInputs) String() string {
	return dara.Prettify(s)
}

func (s MediaConvertJobConfigInputs) GoString() string {
	return s.String()
}

func (s *MediaConvertJobConfigInputs) GetInputFile() *MediaConvertJobConfigInputsInputFile {
	return s.InputFile
}

func (s *MediaConvertJobConfigInputs) GetName() *string {
	return s.Name
}

func (s *MediaConvertJobConfigInputs) SetInputFile(v *MediaConvertJobConfigInputsInputFile) *MediaConvertJobConfigInputs {
	s.InputFile = v
	return s
}

func (s *MediaConvertJobConfigInputs) SetName(v string) *MediaConvertJobConfigInputs {
	s.Name = &v
	return s
}

func (s *MediaConvertJobConfigInputs) Validate() error {
	if s.InputFile != nil {
		if err := s.InputFile.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type MediaConvertJobConfigInputsInputFile struct {
	// The URL or ID of the media asset file.
	//
	// - When Type is set to OSS, the value is a URL that supports the OSS or HTTP protocol. Do not include signature parameters. Otherwise, permission verification may fail.
	//
	// - When Type is set to Media, the value is a media asset ID. By default, the source stream is used as the input.
	//
	// example:
	//
	// http://bucket.loction.aliyuncs.com/path/to/video.mp4
	Media *string `json:"Media,omitempty" xml:"Media,omitempty"`
	// The media file type. Valid values:
	//
	// - OSS: OSS file.
	//
	// - Media: Media asset file.
	//
	// example:
	//
	// OSS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s MediaConvertJobConfigInputsInputFile) String() string {
	return dara.Prettify(s)
}

func (s MediaConvertJobConfigInputsInputFile) GoString() string {
	return s.String()
}

func (s *MediaConvertJobConfigInputsInputFile) GetMedia() *string {
	return s.Media
}

func (s *MediaConvertJobConfigInputsInputFile) GetType() *string {
	return s.Type
}

func (s *MediaConvertJobConfigInputsInputFile) SetMedia(v string) *MediaConvertJobConfigInputsInputFile {
	s.Media = &v
	return s
}

func (s *MediaConvertJobConfigInputsInputFile) SetType(v string) *MediaConvertJobConfigInputsInputFile {
	s.Type = &v
	return s
}

func (s *MediaConvertJobConfigInputsInputFile) Validate() error {
	return dara.Validate(s)
}

type MediaConvertJobConfigOutputGroups struct {
	// The group information configuration.
	GroupConfig *MediaConvertJobConfigOutputGroupsGroupConfig `json:"GroupConfig,omitempty" xml:"GroupConfig,omitempty" type:"Struct"`
	// The name of the output group.
	//
	// example:
	//
	// hls-group
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The list of single-output transcoding configurations. Each configuration in the array represents an output stream file.
	Outputs []*MediaConvertJobConfigOutputGroupsOutputs `json:"Outputs,omitempty" xml:"Outputs,omitempty" type:"Repeated"`
}

func (s MediaConvertJobConfigOutputGroups) String() string {
	return dara.Prettify(s)
}

func (s MediaConvertJobConfigOutputGroups) GoString() string {
	return s.String()
}

func (s *MediaConvertJobConfigOutputGroups) GetGroupConfig() *MediaConvertJobConfigOutputGroupsGroupConfig {
	return s.GroupConfig
}

func (s *MediaConvertJobConfigOutputGroups) GetName() *string {
	return s.Name
}

func (s *MediaConvertJobConfigOutputGroups) GetOutputs() []*MediaConvertJobConfigOutputGroupsOutputs {
	return s.Outputs
}

func (s *MediaConvertJobConfigOutputGroups) SetGroupConfig(v *MediaConvertJobConfigOutputGroupsGroupConfig) *MediaConvertJobConfigOutputGroups {
	s.GroupConfig = v
	return s
}

func (s *MediaConvertJobConfigOutputGroups) SetName(v string) *MediaConvertJobConfigOutputGroups {
	s.Name = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroups) SetOutputs(v []*MediaConvertJobConfigOutputGroupsOutputs) *MediaConvertJobConfigOutputGroups {
	s.Outputs = v
	return s
}

func (s *MediaConvertJobConfigOutputGroups) Validate() error {
	if s.GroupConfig != nil {
		if err := s.GroupConfig.Validate(); err != nil {
			return err
		}
	}
	if s.Outputs != nil {
		for _, item := range s.Outputs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type MediaConvertJobConfigOutputGroupsGroupConfig struct {
	// The extended configuration of the manifest file. This feature allows you to reference an existing manifest file and generate a new manifest file by combining it with the current output group results.
	ManifestExtend *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtend `json:"ManifestExtend,omitempty" xml:"ManifestExtend,omitempty" type:"Struct"`
	// The name of the manifest file. When Type is set to Hls or Dash, this parameter specifies the file name of the generated manifest file.
	//
	// example:
	//
	// manifest
	ManifestName *string `json:"ManifestName,omitempty" xml:"ManifestName,omitempty"`
	// The output directory of the group. All files generated by this OutputGroup are stored in this directory.
	OutputFileBase *MediaConvertJobConfigOutputGroupsGroupConfigOutputFileBase `json:"OutputFileBase,omitempty" xml:"OutputFileBase,omitempty" type:"Struct"`
	// The output group type. Valid values:
	//
	// - File: Independent file.
	//
	// - Hls: HTTP Live Streaming (HLS) protocol file that generates an adaptive streaming playlist.
	//
	// example:
	//
	// Hls
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s MediaConvertJobConfigOutputGroupsGroupConfig) String() string {
	return dara.Prettify(s)
}

func (s MediaConvertJobConfigOutputGroupsGroupConfig) GoString() string {
	return s.String()
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfig) GetManifestExtend() *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtend {
	return s.ManifestExtend
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfig) GetManifestName() *string {
	return s.ManifestName
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfig) GetOutputFileBase() *MediaConvertJobConfigOutputGroupsGroupConfigOutputFileBase {
	return s.OutputFileBase
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfig) GetType() *string {
	return s.Type
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfig) SetManifestExtend(v *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtend) *MediaConvertJobConfigOutputGroupsGroupConfig {
	s.ManifestExtend = v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfig) SetManifestName(v string) *MediaConvertJobConfigOutputGroupsGroupConfig {
	s.ManifestName = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfig) SetOutputFileBase(v *MediaConvertJobConfigOutputGroupsGroupConfigOutputFileBase) *MediaConvertJobConfigOutputGroupsGroupConfig {
	s.OutputFileBase = v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfig) SetType(v string) *MediaConvertJobConfigOutputGroupsGroupConfig {
	s.Type = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfig) Validate() error {
	if s.ManifestExtend != nil {
		if err := s.ManifestExtend.Validate(); err != nil {
			return err
		}
	}
	if s.OutputFileBase != nil {
		if err := s.OutputFileBase.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type MediaConvertJobConfigOutputGroupsGroupConfigManifestExtend struct {
	// The conditions used to exclude streams from the referenced manifest file. The AND logic is used within a condition, and the OR logic is used between conditions for filtering.
	Excludes []*MediaConvertJobConfigOutputGroupsGroupConfigManifestExtendExcludes `json:"Excludes,omitempty" xml:"Excludes,omitempty" type:"Repeated"`
	// The referenced manifest file. The value is the Name of the Input.
	//
	// example:
	//
	// Input-Manifest
	InputRef *string `json:"InputRef,omitempty" xml:"InputRef,omitempty"`
}

func (s MediaConvertJobConfigOutputGroupsGroupConfigManifestExtend) String() string {
	return dara.Prettify(s)
}

func (s MediaConvertJobConfigOutputGroupsGroupConfigManifestExtend) GoString() string {
	return s.String()
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtend) GetExcludes() []*MediaConvertJobConfigOutputGroupsGroupConfigManifestExtendExcludes {
	return s.Excludes
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtend) GetInputRef() *string {
	return s.InputRef
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtend) SetExcludes(v []*MediaConvertJobConfigOutputGroupsGroupConfigManifestExtendExcludes) *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtend {
	s.Excludes = v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtend) SetInputRef(v string) *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtend {
	s.InputRef = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtend) Validate() error {
	if s.Excludes != nil {
		for _, item := range s.Excludes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type MediaConvertJobConfigOutputGroupsGroupConfigManifestExtendExcludes struct {
	// Filters items based on the Language field of the stream. This field follows the RFC 5646 standard.
	//
	// example:
	//
	// en
	Language *string `json:"Language,omitempty" xml:"Language,omitempty"`
	// Filters items based on the Name field of the stream.
	//
	// example:
	//
	// audio-1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Filters items based on the Type field of the stream. Valid values:
	//
	// - Audio.
	//
	// - Subtitle.
	//
	// example:
	//
	// Audio
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s MediaConvertJobConfigOutputGroupsGroupConfigManifestExtendExcludes) String() string {
	return dara.Prettify(s)
}

func (s MediaConvertJobConfigOutputGroupsGroupConfigManifestExtendExcludes) GoString() string {
	return s.String()
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtendExcludes) GetLanguage() *string {
	return s.Language
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtendExcludes) GetName() *string {
	return s.Name
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtendExcludes) GetType() *string {
	return s.Type
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtendExcludes) SetLanguage(v string) *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtendExcludes {
	s.Language = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtendExcludes) SetName(v string) *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtendExcludes {
	s.Name = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtendExcludes) SetType(v string) *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtendExcludes {
	s.Type = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfigManifestExtendExcludes) Validate() error {
	return dara.Validate(s)
}

type MediaConvertJobConfigOutputGroupsGroupConfigOutputFileBase struct {
	// The media asset of the file.
	//
	// - When Type is set to OSS, the value is a URL that supports the OSS and HTTP protocols.
	//
	// - When Type is set to Media, the value is a media asset ID. By default, the source stream is used as the input.
	//
	// example:
	//
	// oss://bucket/path/to/dir
	Media *string `json:"Media,omitempty" xml:"Media,omitempty"`
	// The media object type. Valid values:
	//
	// - OSS: Alibaba Cloud OSS file.
	//
	// - Media: Media asset.
	//
	// example:
	//
	// OSS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s MediaConvertJobConfigOutputGroupsGroupConfigOutputFileBase) String() string {
	return dara.Prettify(s)
}

func (s MediaConvertJobConfigOutputGroupsGroupConfigOutputFileBase) GoString() string {
	return s.String()
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfigOutputFileBase) GetMedia() *string {
	return s.Media
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfigOutputFileBase) GetType() *string {
	return s.Type
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfigOutputFileBase) SetMedia(v string) *MediaConvertJobConfigOutputGroupsGroupConfigOutputFileBase {
	s.Media = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfigOutputFileBase) SetType(v string) *MediaConvertJobConfigOutputGroupsGroupConfigOutputFileBase {
	s.Type = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsGroupConfigOutputFileBase) Validate() error {
	return dara.Validate(s)
}

type MediaConvertJobConfigOutputGroupsOutputs struct {
	// The feature parameters. For more information, see [MediaConvertJobFeature](https://help.aliyun.com/document_detail/2979993.html).
	//
	// example:
	//
	// {}
	Features *string `json:"Features,omitempty" xml:"Features,omitempty"`
	// The HLS group configuration. This parameter configures the behavior of the current stream in the manifest. This parameter takes effect only when the group type is Hls.
	HlsGroupConfig *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig `json:"HlsGroupConfig,omitempty" xml:"HlsGroupConfig,omitempty" type:"Struct"`
	// The name of the transcoding output. This name is used only to label the output.
	//
	// example:
	//
	// group-output
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The file name of the transcoding output. This parameter is used together with OutputFileBase in GroupConfig.
	//
	// example:
	//
	// 720p.mp4
	OutputFileName *string `json:"OutputFileName,omitempty" xml:"OutputFileName,omitempty"`
	// The override parameters in JSON string format. This parameter allows you to override the parameters associated with the transcoding template.
	//
	// example:
	//
	// {}
	OverrideParams *string `json:"OverrideParams,omitempty" xml:"OverrideParams,omitempty"`
	// The priority. A larger value indicates a higher priority. Valid values: 1 to 10. Default value: 6.
	//
	// example:
	//
	// 6
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// The ID of the transcoding template.
	//
	// example:
	//
	// ****96e8864746a0b6f3****
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s MediaConvertJobConfigOutputGroupsOutputs) String() string {
	return dara.Prettify(s)
}

func (s MediaConvertJobConfigOutputGroupsOutputs) GoString() string {
	return s.String()
}

func (s *MediaConvertJobConfigOutputGroupsOutputs) GetFeatures() *string {
	return s.Features
}

func (s *MediaConvertJobConfigOutputGroupsOutputs) GetHlsGroupConfig() *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig {
	return s.HlsGroupConfig
}

func (s *MediaConvertJobConfigOutputGroupsOutputs) GetName() *string {
	return s.Name
}

func (s *MediaConvertJobConfigOutputGroupsOutputs) GetOutputFileName() *string {
	return s.OutputFileName
}

func (s *MediaConvertJobConfigOutputGroupsOutputs) GetOverrideParams() *string {
	return s.OverrideParams
}

func (s *MediaConvertJobConfigOutputGroupsOutputs) GetPriority() *int32 {
	return s.Priority
}

func (s *MediaConvertJobConfigOutputGroupsOutputs) GetTemplateId() *string {
	return s.TemplateId
}

func (s *MediaConvertJobConfigOutputGroupsOutputs) SetFeatures(v string) *MediaConvertJobConfigOutputGroupsOutputs {
	s.Features = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsOutputs) SetHlsGroupConfig(v *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) *MediaConvertJobConfigOutputGroupsOutputs {
	s.HlsGroupConfig = v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsOutputs) SetName(v string) *MediaConvertJobConfigOutputGroupsOutputs {
	s.Name = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsOutputs) SetOutputFileName(v string) *MediaConvertJobConfigOutputGroupsOutputs {
	s.OutputFileName = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsOutputs) SetOverrideParams(v string) *MediaConvertJobConfigOutputGroupsOutputs {
	s.OverrideParams = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsOutputs) SetPriority(v int32) *MediaConvertJobConfigOutputGroupsOutputs {
	s.Priority = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsOutputs) SetTemplateId(v string) *MediaConvertJobConfigOutputGroupsOutputs {
	s.TemplateId = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsOutputs) Validate() error {
	if s.HlsGroupConfig != nil {
		if err := s.HlsGroupConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig struct {
	// The audio group referenced by this video stream. This parameter takes effect when Type is set to video.
	//
	// Default value: audio.
	//
	// example:
	//
	// audio
	AudioGroup *string `json:"AudioGroup,omitempty" xml:"AudioGroup,omitempty"`
	// Specifies whether to automatically select the stream. This parameter takes effect when Type is set to audio or subtitle.
	//
	// example:
	//
	// true
	AutoSelect *string `json:"AutoSelect,omitempty" xml:"AutoSelect,omitempty"`
	// Specifies whether to force the display of the stream. This parameter takes effect when Type is set to audio or subtitle.
	//
	// example:
	//
	// true
	Forced *string `json:"Forced,omitempty" xml:"Forced,omitempty"`
	// The GROUP_ID attribute of this output stream in the HLS manifest. This attribute takes effect when Type is set to audio or subtitle.
	//
	// Default value: the same as the value of Type.
	//
	// example:
	//
	// audio
	Group *string `json:"Group,omitempty" xml:"Group,omitempty"`
	// Specifies whether to set the stream as the default stream. This parameter takes effect when Type is set to audio or subtitle. Only one default stream is allowed in the same group.
	//
	// example:
	//
	// false
	IsDefault *string `json:"IsDefault,omitempty" xml:"IsDefault,omitempty"`
	// The LANGUAGE attribute of this output stream in the HLS manifest. This attribute takes effect when Type is set to audio or subtitle and must follow the RFC 5646 standard.
	//
	// example:
	//
	// zh
	Language *string `json:"Language,omitempty" xml:"Language,omitempty"`
	// The NAME attribute of this output stream in the HLS manifest. This parameter is **required*	- when Type is set to audio or subtitle.
	//
	// example:
	//
	// audio
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The subtitle group referenced by this video stream. This parameter takes effect when Type is set to video or hybrid.
	//
	// Default value: subtitle.
	//
	// example:
	//
	// subtitle
	SubtitleGroup *string `json:"SubtitleGroup,omitempty" xml:"SubtitleGroup,omitempty"`
	// Specifies the output stream type. Valid values:
	//
	// - video: Video stream. Only video-related settings are retained during processing.
	//
	// - audio: Audio stream. Only audio-related settings are retained during processing.
	//
	// - subtitle: Subtitle stream. Only subtitle-related settings are retained during processing.
	//
	// - hybrid: Hybrid stream. Both audio- and video-related settings are retained during processing.
	//
	// Default value: hybrid.
	//
	// example:
	//
	// hybrid
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) String() string {
	return dara.Prettify(s)
}

func (s MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) GoString() string {
	return s.String()
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) GetAudioGroup() *string {
	return s.AudioGroup
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) GetAutoSelect() *string {
	return s.AutoSelect
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) GetForced() *string {
	return s.Forced
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) GetGroup() *string {
	return s.Group
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) GetIsDefault() *string {
	return s.IsDefault
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) GetLanguage() *string {
	return s.Language
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) GetName() *string {
	return s.Name
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) GetSubtitleGroup() *string {
	return s.SubtitleGroup
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) GetType() *string {
	return s.Type
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) SetAudioGroup(v string) *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig {
	s.AudioGroup = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) SetAutoSelect(v string) *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig {
	s.AutoSelect = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) SetForced(v string) *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig {
	s.Forced = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) SetGroup(v string) *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig {
	s.Group = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) SetIsDefault(v string) *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig {
	s.IsDefault = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) SetLanguage(v string) *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig {
	s.Language = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) SetName(v string) *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig {
	s.Name = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) SetSubtitleGroup(v string) *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig {
	s.SubtitleGroup = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) SetType(v string) *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig {
	s.Type = &v
	return s
}

func (s *MediaConvertJobConfigOutputGroupsOutputsHlsGroupConfig) Validate() error {
	return dara.Validate(s)
}
