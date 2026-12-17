// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitFpShotJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFpShotConfig(v string) *SubmitFpShotJobRequest
	GetFpShotConfig() *string
	SetInput(v string) *SubmitFpShotJobRequest
	GetInput() *string
	SetOwnerAccount(v string) *SubmitFpShotJobRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *SubmitFpShotJobRequest
	GetOwnerId() *int64
	SetPipelineId(v string) *SubmitFpShotJobRequest
	GetPipelineId() *string
	SetResourceOwnerAccount(v string) *SubmitFpShotJobRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *SubmitFpShotJobRequest
	GetResourceOwnerId() *int64
	SetUserData(v string) *SubmitFpShotJobRequest
	GetUserData() *string
}

type SubmitFpShotJobRequest struct {
	// The video fingerprinting configuration. It is a JSON object. For more information, see [FpShotConfig details](https://help.aliyun.com/document_detail/93568.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// {
	//
	//       "PrimaryKey": "12345****",
	//
	//       "SaveType": "save",
	//
	//       "FpDBId": "417f2ada5999daf****"
	//
	// }
	FpShotConfig *string `json:"FpShotConfig,omitempty" xml:"FpShotConfig,omitempty"`
	// The job input file URL. OSS URLs, HTTP URLs, and ApsaraVideo VOD media asset URLs are supported.
	//
	// - OSS URL: an OSS triplet in JSON string format. Example: {"Bucket":"test-bucket","Location":"oss-cn-shanghai","Object":"test.mp4"}.
	//
	// - HTTP URL: a publicly downloadable URL. Example: http://example-test-****.mp4.
	//
	// - ApsaraVideo VOD media asset URL: a media asset ID in JSON string format. Example: {"MediaId":"99238***321"}.
	//
	//
	//
	//
	// > The region of the OSS bucket and the storage region of the media asset must be the same as the region of ApsaraVideo Media Processing (MPS).
	//
	// This parameter is required.
	//
	// example:
	//
	// {"Bucket":"example-bucket-****","Location":"oss-cn-shanghai","Object":"example-****.flv"}
	Input        *string `json:"Input,omitempty" xml:"Input,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The ID of the MPS queue. It is used to bind message notifications. You can obtain the ID by choosing **ApsaraVideo Media Processing console*	- > **Global Settings*	- > **MPS Queues**.
	//
	// example:
	//
	// 88c6ca184c0e47098a5b665e2a12****
	PipelineId           *string `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The custom user data. The maximum length is 128 bytes. It cannot start with a special character.
	//
	// example:
	//
	// testid-****
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitFpShotJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitFpShotJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitFpShotJobRequest) GetFpShotConfig() *string {
	return s.FpShotConfig
}

func (s *SubmitFpShotJobRequest) GetInput() *string {
	return s.Input
}

func (s *SubmitFpShotJobRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *SubmitFpShotJobRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *SubmitFpShotJobRequest) GetPipelineId() *string {
	return s.PipelineId
}

func (s *SubmitFpShotJobRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *SubmitFpShotJobRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *SubmitFpShotJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitFpShotJobRequest) SetFpShotConfig(v string) *SubmitFpShotJobRequest {
	s.FpShotConfig = &v
	return s
}

func (s *SubmitFpShotJobRequest) SetInput(v string) *SubmitFpShotJobRequest {
	s.Input = &v
	return s
}

func (s *SubmitFpShotJobRequest) SetOwnerAccount(v string) *SubmitFpShotJobRequest {
	s.OwnerAccount = &v
	return s
}

func (s *SubmitFpShotJobRequest) SetOwnerId(v int64) *SubmitFpShotJobRequest {
	s.OwnerId = &v
	return s
}

func (s *SubmitFpShotJobRequest) SetPipelineId(v string) *SubmitFpShotJobRequest {
	s.PipelineId = &v
	return s
}

func (s *SubmitFpShotJobRequest) SetResourceOwnerAccount(v string) *SubmitFpShotJobRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *SubmitFpShotJobRequest) SetResourceOwnerId(v int64) *SubmitFpShotJobRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *SubmitFpShotJobRequest) SetUserData(v string) *SubmitFpShotJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitFpShotJobRequest) Validate() error {
	return dara.Validate(s)
}
