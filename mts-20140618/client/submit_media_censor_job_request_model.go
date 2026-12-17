// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitMediaCensorJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBarrages(v string) *SubmitMediaCensorJobRequest
	GetBarrages() *string
	SetCoverImages(v string) *SubmitMediaCensorJobRequest
	GetCoverImages() *string
	SetDescription(v string) *SubmitMediaCensorJobRequest
	GetDescription() *string
	SetExternalUrl(v string) *SubmitMediaCensorJobRequest
	GetExternalUrl() *string
	SetInput(v string) *SubmitMediaCensorJobRequest
	GetInput() *string
	SetOwnerAccount(v string) *SubmitMediaCensorJobRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *SubmitMediaCensorJobRequest
	GetOwnerId() *int64
	SetPipelineId(v string) *SubmitMediaCensorJobRequest
	GetPipelineId() *string
	SetResourceOwnerAccount(v string) *SubmitMediaCensorJobRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *SubmitMediaCensorJobRequest
	GetResourceOwnerId() *int64
	SetTitle(v string) *SubmitMediaCensorJobRequest
	GetTitle() *string
	SetUserData(v string) *SubmitMediaCensorJobRequest
	GetUserData() *string
	SetVideoCensorConfig(v string) *SubmitMediaCensorJobRequest
	GetVideoCensorConfig() *string
}

type SubmitMediaCensorJobRequest struct {
	// The string.
	//
	// example:
	//
	// hello world
	Barrages *string `json:"Barrages,omitempty" xml:"Barrages,omitempty"`
	// The OSS files of cover images. You can obtain the files from **ApsaraVideo Media Processing console*	- > **Media Management*	- > **Media Library**. A maximum of five cover images are supported. This is a JSON array.
	//
	// - Bucket: The name of the OSS bucket for the input file.
	//
	// - Location: The OSS region, which must be the same as the region of the ApsaraVideo Media Processing service.
	//
	// - Object: The OSS object to be moderated.
	//
	//     > The Object value cannot start with a forward slash (/). Otherwise, the API call fails.
	//
	// example:
	//
	// [{"Bucket":"example-bucket-****","Location":"oss-cn-shanghai","Object":"example-****.jpeg"}]
	CoverImages *string `json:"CoverImages,omitempty" xml:"CoverImages,omitempty"`
	// The video description. The maximum length is 128 bytes.
	//
	// example:
	//
	// example description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The URL of the video.
	ExternalUrl *string `json:"ExternalUrl,omitempty" xml:"ExternalUrl,omitempty"`
	// The OSS address of the media file to be moderated. Video files and audio files are supported. You can obtain the address from **ApsaraVideo Media Processing console*	- > **Media Management*	- > **Media Library**. To moderate image files, use the `CoverImage` parameter. This is a JSON object. For more information, see [Input](https://help.aliyun.com/document_detail/29253.html).
	//
	// - Bucket: The name of the OSS bucket for the input file.
	//
	// - Location: The OSS region, which must be the same as the region of the ApsaraVideo Media Processing service.
	//
	// - Object: The OSS object to be moderated.
	//
	//     > The Object value cannot start with a forward slash (/). Otherwise, the API call fails.
	//
	// example:
	//
	// {"Bucket":"example-bucket-****","Location":"oss-cn-shanghai","Object":"example-****.flv"}
	Input        *string `json:"Input,omitempty" xml:"Input,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The MPS queue ID, which is used to bindmessage notifications. You can obtain the ID from **ApsaraVideo Media Processing console*	- > **Global Settings*	- > **MPS Queue**. If you leave this parameter empty, the default MPS queue is used to run the task. The default MPS queue supports a concurrency of 10. To increase the concurrency, <props="china">[submit a ticket](https://selfservice.console.aliyun.com/ticket/category/mts/recommend/1186)<props="intl">[submit a ticket](https://workorder-intl.console.aliyun.com/?spm=5176.12246746.top-nav.ditem-sub.35da7bbcitpQnr#/ticket/createIndex).
	//
	// > MPS queues can be created only in the backend. For related query and update operations, see [UpdatePipeline](https://help.aliyun.com/document_detail/188374.html).
	//
	// example:
	//
	// b22c173cced04565b1f38f1ecc39****
	PipelineId           *string `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The video title. The maximum length is 64 bytes.
	//
	// example:
	//
	// Hello World
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The custom user data. The maximum length is 128 bytes.
	//
	// example:
	//
	// UserDatatestid-001-****
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
	// The video moderation configuration and the OSS address for output snapshots. You can obtain the address from **ApsaraVideo Media Processing console*	- > **Media Management*	- > **Media Library**.
	//
	// JSON object.
	//
	// - OutputFile:
	//
	//     - Bucket: The name of the OSS bucket for the output file.
	//
	//     - Location: The OSS region, which must be the same as the region of the ApsaraVideo Media Processing service.
	//
	//     - Object: The OSS object to be moderated. {Count} is the placeholder for the sequence number of captured frames.
	//
	//    The detailed moderation results are saved in the same folder as OutputFile, named {jobId}.output. For the specific field format of the output file, see [Content moderation result file fields](https://help.aliyun.com/document_detail/609186.html).
	//
	// - StoreVideoTimeline: Specifies whether to output a `{jobId}.video_timeline` file and store it in OSS. Set the value to true to output the file or false to skip the output. If you leave this parameter empty, the file is not output by default. For the file format, see [QueryMediaCensorJobDetail (videoTimeline example)](https://help.aliyun.com/document_detail/91779.html).
	//
	// - SaveType: The output mode. Set the value to abnormal to output only problematic frames, or all to output all frames.
	//
	// - Biztype: The moderation template. The default template is common. If you leave this parameter empty, common is used by default. To customize a moderation template, submit a ticket and then enter the user UID in this field.
	//
	// - Scene: The detection scenario. You can select detection scenarios. If you leave this parameter empty, terrorism and pornography detection are used by default. Available scenarios:
	//
	//     - porn: Pornography detection
	//
	//     - terrorism: Terrorism detection
	//
	//     - ad: Image and text violation detection
	//
	//     - live: Undesirable scene detection
	//
	//     - logo: Logo detection
	//
	//     - audio: Audio anti-spam detection
	//
	//  > For input files with audio tracks, the audio scenario performs audio moderation. Do not specify audio for input files without audio tracks.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"Scenes" : ["porn"], "OutputFile":{"Bucket": "example-001","Location": "oss-cn-hangzhou","Object": "test/example-{Count}.jpg"},"SaveType" : "abnormal","BizType":"common"}
	VideoCensorConfig *string `json:"VideoCensorConfig,omitempty" xml:"VideoCensorConfig,omitempty"`
}

func (s SubmitMediaCensorJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitMediaCensorJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitMediaCensorJobRequest) GetBarrages() *string {
	return s.Barrages
}

func (s *SubmitMediaCensorJobRequest) GetCoverImages() *string {
	return s.CoverImages
}

func (s *SubmitMediaCensorJobRequest) GetDescription() *string {
	return s.Description
}

func (s *SubmitMediaCensorJobRequest) GetExternalUrl() *string {
	return s.ExternalUrl
}

func (s *SubmitMediaCensorJobRequest) GetInput() *string {
	return s.Input
}

func (s *SubmitMediaCensorJobRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *SubmitMediaCensorJobRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *SubmitMediaCensorJobRequest) GetPipelineId() *string {
	return s.PipelineId
}

func (s *SubmitMediaCensorJobRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *SubmitMediaCensorJobRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *SubmitMediaCensorJobRequest) GetTitle() *string {
	return s.Title
}

func (s *SubmitMediaCensorJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitMediaCensorJobRequest) GetVideoCensorConfig() *string {
	return s.VideoCensorConfig
}

func (s *SubmitMediaCensorJobRequest) SetBarrages(v string) *SubmitMediaCensorJobRequest {
	s.Barrages = &v
	return s
}

func (s *SubmitMediaCensorJobRequest) SetCoverImages(v string) *SubmitMediaCensorJobRequest {
	s.CoverImages = &v
	return s
}

func (s *SubmitMediaCensorJobRequest) SetDescription(v string) *SubmitMediaCensorJobRequest {
	s.Description = &v
	return s
}

func (s *SubmitMediaCensorJobRequest) SetExternalUrl(v string) *SubmitMediaCensorJobRequest {
	s.ExternalUrl = &v
	return s
}

func (s *SubmitMediaCensorJobRequest) SetInput(v string) *SubmitMediaCensorJobRequest {
	s.Input = &v
	return s
}

func (s *SubmitMediaCensorJobRequest) SetOwnerAccount(v string) *SubmitMediaCensorJobRequest {
	s.OwnerAccount = &v
	return s
}

func (s *SubmitMediaCensorJobRequest) SetOwnerId(v int64) *SubmitMediaCensorJobRequest {
	s.OwnerId = &v
	return s
}

func (s *SubmitMediaCensorJobRequest) SetPipelineId(v string) *SubmitMediaCensorJobRequest {
	s.PipelineId = &v
	return s
}

func (s *SubmitMediaCensorJobRequest) SetResourceOwnerAccount(v string) *SubmitMediaCensorJobRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *SubmitMediaCensorJobRequest) SetResourceOwnerId(v int64) *SubmitMediaCensorJobRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *SubmitMediaCensorJobRequest) SetTitle(v string) *SubmitMediaCensorJobRequest {
	s.Title = &v
	return s
}

func (s *SubmitMediaCensorJobRequest) SetUserData(v string) *SubmitMediaCensorJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitMediaCensorJobRequest) SetVideoCensorConfig(v string) *SubmitMediaCensorJobRequest {
	s.VideoCensorConfig = &v
	return s
}

func (s *SubmitMediaCensorJobRequest) Validate() error {
	return dara.Validate(s)
}
