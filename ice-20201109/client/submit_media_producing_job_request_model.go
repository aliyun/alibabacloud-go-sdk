// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitMediaProducingJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *SubmitMediaProducingJobRequest
	GetClientToken() *string
	SetClipsParam(v string) *SubmitMediaProducingJobRequest
	GetClipsParam() *string
	SetEditingProduceConfig(v string) *SubmitMediaProducingJobRequest
	GetEditingProduceConfig() *string
	SetMediaMetadata(v string) *SubmitMediaProducingJobRequest
	GetMediaMetadata() *string
	SetOutputMediaConfig(v string) *SubmitMediaProducingJobRequest
	GetOutputMediaConfig() *string
	SetOutputMediaTarget(v string) *SubmitMediaProducingJobRequest
	GetOutputMediaTarget() *string
	SetProjectId(v string) *SubmitMediaProducingJobRequest
	GetProjectId() *string
	SetProjectMetadata(v string) *SubmitMediaProducingJobRequest
	GetProjectMetadata() *string
	SetSource(v string) *SubmitMediaProducingJobRequest
	GetSource() *string
	SetTemplateId(v string) *SubmitMediaProducingJobRequest
	GetTemplateId() *string
	SetTimeline(v string) *SubmitMediaProducingJobRequest
	GetTimeline() *string
	SetUserData(v string) *SubmitMediaProducingJobRequest
	GetUserData() *string
}

type SubmitMediaProducingJobRequest struct {
	// Ensures the idempotence of the request. You can generate a parameter value from your client to ensure that the parameter value is unique across different requests. ClientToken only supports ASCII characters and cannot exceed 64 characters.
	//
	// example:
	//
	// ****12e8864746a0a398****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The material parameters corresponding to the template, in JSON format. When TemplateId is not empty, ClipsParam cannot be empty. For the specific format, see [Create and use common templates](https://help.aliyun.com/document_detail/445399.html) and [Create and use advanced templates](https://help.aliyun.com/document_detail/445389.html).
	//
	// example:
	//
	// See the template usage documentation
	ClipsParam *string `json:"ClipsParam,omitempty" xml:"ClipsParam,omitempty"`
	// The editing and producing parameters. For configuration details, see [EditingProduceConfig parameter details](~~357745#section-8a4-pb2-hkv~~).
	//
	// >
	//
	// >If no cover image is configured in EditingProduceConfig, the first frame of the video is used as the cover by default.
	//
	// - AutoRegisterInputVodMedia: specifies whether to automatically register the VOD media assets in your timeline to IMS. Default value: true.
	//
	// - OutputWebmTransparentChannel: specifies whether to output the video with a transparent channel. Default value: false.
	//
	// - CoverConfig: the custom cover image parameters.
	//
	// - ...
	//
	// example:
	//
	// {
	//
	//       "AutoRegisterInputVodMedia": "true",
	//
	//       "OutputWebmTransparentChannel": "true"
	//
	// }
	EditingProduceConfig *string `json:"EditingProduceConfig,omitempty" xml:"EditingProduceConfig,omitempty"`
	// The metadata of the produced video, in JSON format. For the specific structure definition, see [MediaMetadata](~~357745#97ff26d0e3c28~~).
	//
	// example:
	//
	// {
	//
	//       "Title":"test-title",
	//
	//       "Tags":"test-tags1,tags2"
	//
	// }
	MediaMetadata *string `json:"MediaMetadata,omitempty" xml:"MediaMetadata,omitempty"`
	// The target configuration of the output product, in JSON format. You can set the URL of the output product in OSS or the storage location in the VOD bucket.
	//
	// - When the output is to OSS, the MediaURL parameter of the output target is required.
	//
	// - When the output is to VOD, the StorageLocation and FileName parameters are required.
	//
	// [OutputMediaConfig parameter examples](~~357745#title-4j6-ve7-g31~~).
	//
	// This parameter is required.
	//
	// example:
	//
	// {"MediaURL":"https://example-bucket.oss-cn-shanghai.aliyuncs.com/example.mp4"}
	OutputMediaConfig *string `json:"OutputMediaConfig,omitempty" xml:"OutputMediaConfig,omitempty"`
	// The target type of the output product. Valid values:
	//
	// - oss-object: an OSS object in an Alibaba Cloud OSS bucket.
	//
	// - vod-media: a media asset in Alibaba Cloud VOD.
	//
	// - S3: output based on the S3 protocol.
	//
	// example:
	//
	// oss-object
	OutputMediaTarget *string `json:"OutputMediaTarget,omitempty" xml:"OutputMediaTarget,omitempty"`
	// The ID of the editing project. You can call the [CreateEditingProject](https://help.aliyun.com/document_detail/441137.html) operation to create an editing project and obtain the ProjectId parameter to submit an editing task.
	//
	// 	Notice: You must specify one of the ProjectId, Timeline, and TemplateId parameters, and leave the other two parameters empty.</notice>
	//
	// example:
	//
	// xxxxxfb2101cb318xxxxx
	ProjectId *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The metadata information of the editing project, in JSON format. For the specific structure definition, see [ProjectMetadata](~~357745#title-yvp-81k-wff~~).
	//
	// example:
	//
	// {"Description":"Edited video description","Title":"Editing title test"}
	ProjectMetadata *string `json:"ProjectMetadata,omitempty" xml:"ProjectMetadata,omitempty"`
	// The source of the editing and producing request. Valid values:
	//
	// - OpenAPI: direct API requests.
	//
	// - AliyunConsole: requests from the Alibaba Cloud Management Console.
	//
	// - WebSDK: requests from frontend pages integrated with WebSDK.
	//
	// example:
	//
	// OPENAPI
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The ID of the template. This parameter is used to quickly build a timeline with a low threshold. Video editing based on common templates and advanced templates is supported.
	//
	// - When you use a template ID to submit a media editing and producing job, you must provide the ClipsParam parameter to flexibly adjust or replace materials in the template.
	//
	// - You can invoke the [GetTemplate](https://help.aliyun.com/document_detail/441164.html) operation to obtain template information.
	//
	// 	Notice: You must specify one of the ProjectId, Timeline, and TemplateId parameters, and leave the other two parameters empty.
	//
	// example:
	//
	// ****96e8864746a0b6f3****
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The timeline of the cloud editing task. When you need to arrange materials and design special effects based on video ideas, you can manually construct the Timeline parameter.
	//
	// - A timeline mainly includes three types of objects: tracks, materials, and effects. For more information, see [Timeline configurations](https://help.aliyun.com/document_detail/198823.html).
	//
	// - For more timeline configuration examples, see [Best practices](https://help.aliyun.com/document_detail/2766669.html).
	//
	// 	Notice: You must specify one of the ProjectId, Timeline, and TemplateId parameters, and leave the other two parameters empty.</notice>
	//
	// example:
	//
	// {"VideoTracks":[{"VideoTrackClips":[{"MediaId":"****4d7cf14dc7b83b0e801c****"},{"MediaId":"****4d7cf14dc7b83b0e801c****"}]}]}
	Timeline *string `json:"Timeline,omitempty" xml:"Timeline,omitempty"`
	// The custom settings, in JSON format. The maximum length is 512 bytes. [Task completion callback configurations](https://help.aliyun.com/document_detail/451631.html) are supported. Parameters:
	//
	// - NotifyAddress: the callback URL for task completion.
	//
	// - RegisterMediaNotifyAddress: the callback URL for the completion of produced media asset analysis.
	//
	// example:
	//
	// {"NotifyAddress":"https://xx.com/xx","RegisterMediaNotifyAddress":"https://xxx.com/xx"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitMediaProducingJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitMediaProducingJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitMediaProducingJobRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *SubmitMediaProducingJobRequest) GetClipsParam() *string {
	return s.ClipsParam
}

func (s *SubmitMediaProducingJobRequest) GetEditingProduceConfig() *string {
	return s.EditingProduceConfig
}

func (s *SubmitMediaProducingJobRequest) GetMediaMetadata() *string {
	return s.MediaMetadata
}

func (s *SubmitMediaProducingJobRequest) GetOutputMediaConfig() *string {
	return s.OutputMediaConfig
}

func (s *SubmitMediaProducingJobRequest) GetOutputMediaTarget() *string {
	return s.OutputMediaTarget
}

func (s *SubmitMediaProducingJobRequest) GetProjectId() *string {
	return s.ProjectId
}

func (s *SubmitMediaProducingJobRequest) GetProjectMetadata() *string {
	return s.ProjectMetadata
}

func (s *SubmitMediaProducingJobRequest) GetSource() *string {
	return s.Source
}

func (s *SubmitMediaProducingJobRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *SubmitMediaProducingJobRequest) GetTimeline() *string {
	return s.Timeline
}

func (s *SubmitMediaProducingJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitMediaProducingJobRequest) SetClientToken(v string) *SubmitMediaProducingJobRequest {
	s.ClientToken = &v
	return s
}

func (s *SubmitMediaProducingJobRequest) SetClipsParam(v string) *SubmitMediaProducingJobRequest {
	s.ClipsParam = &v
	return s
}

func (s *SubmitMediaProducingJobRequest) SetEditingProduceConfig(v string) *SubmitMediaProducingJobRequest {
	s.EditingProduceConfig = &v
	return s
}

func (s *SubmitMediaProducingJobRequest) SetMediaMetadata(v string) *SubmitMediaProducingJobRequest {
	s.MediaMetadata = &v
	return s
}

func (s *SubmitMediaProducingJobRequest) SetOutputMediaConfig(v string) *SubmitMediaProducingJobRequest {
	s.OutputMediaConfig = &v
	return s
}

func (s *SubmitMediaProducingJobRequest) SetOutputMediaTarget(v string) *SubmitMediaProducingJobRequest {
	s.OutputMediaTarget = &v
	return s
}

func (s *SubmitMediaProducingJobRequest) SetProjectId(v string) *SubmitMediaProducingJobRequest {
	s.ProjectId = &v
	return s
}

func (s *SubmitMediaProducingJobRequest) SetProjectMetadata(v string) *SubmitMediaProducingJobRequest {
	s.ProjectMetadata = &v
	return s
}

func (s *SubmitMediaProducingJobRequest) SetSource(v string) *SubmitMediaProducingJobRequest {
	s.Source = &v
	return s
}

func (s *SubmitMediaProducingJobRequest) SetTemplateId(v string) *SubmitMediaProducingJobRequest {
	s.TemplateId = &v
	return s
}

func (s *SubmitMediaProducingJobRequest) SetTimeline(v string) *SubmitMediaProducingJobRequest {
	s.Timeline = &v
	return s
}

func (s *SubmitMediaProducingJobRequest) SetUserData(v string) *SubmitMediaProducingJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitMediaProducingJobRequest) Validate() error {
	return dara.Validate(s)
}
