// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitMediaInfoJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAsync(v bool) *SubmitMediaInfoJobRequest
	GetAsync() *bool
	SetConfig(v string) *SubmitMediaInfoJobRequest
	GetConfig() *string
	SetInput(v string) *SubmitMediaInfoJobRequest
	GetInput() *string
	SetOwnerAccount(v string) *SubmitMediaInfoJobRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *SubmitMediaInfoJobRequest
	GetOwnerId() *int64
	SetPipelineId(v string) *SubmitMediaInfoJobRequest
	GetPipelineId() *string
	SetResourceOwnerAccount(v string) *SubmitMediaInfoJobRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *SubmitMediaInfoJobRequest
	GetResourceOwnerId() *int64
	SetUserData(v string) *SubmitMediaInfoJobRequest
	GetUserData() *string
}

type SubmitMediaInfoJobRequest struct {
	// Specifies whether to submit an asynchronous job. Valid values:
	//
	// - **true**: submits an asynchronous job. This value is recommended.
	//
	// - **false**: does not submit an asynchronous job.
	//
	// example:
	//
	// true
	Async *bool `json:"Async,omitempty" xml:"Async,omitempty"`
	// The additional configuration for media information analysis, which is a JSON string. Currently, only the needMd5 field (Boolean) is supported. This field specifies whether to calculate and return the MD5 hash value of the input media file. This field takes effect only for asynchronous jobs (when Async is set to **true**). If this field is not configured, the MD5 hash value is not calculated.
	//
	// example:
	//
	// {"needMd5":true}
	Config *string `json:"Config,omitempty" xml:"Config,omitempty"`
	// The job input. For more information, see [Input details](~~29253#section-f3p-d24-y2b~~).
	//
	// > - In ApsaraVideo Media Processing API operations, the Object parameter must be [URL-encoded](https://help.aliyun.com/document_detail/423796.html) based on UTF-8 before use.
	//
	// - The region of the OSS bucket must be the same as the region where MPS is deployed.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"Bucket":"example-bucket","Location":"example-location","Object":"example%2Fexample.flv"}
	Input        *string `json:"Input,omitempty" xml:"Input,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The ID of the MPS queue. For more information, see [Terms](https://help.aliyun.com/document_detail/29197.html).
	//
	// - Valid values: You can query and create MPS queues in the [MPS console](https://mps.console.aliyun.com/overview) by choosing **Global Settings*	- > **MPS Queues**.
	//
	// - If you need asynchronous notifications, attach an MNS message to the MPS queue. For more information, see <props="china">[Accept message notifications](https://help.aliyun.com/document_detail/42618.html)<props="intl">[Accept message notifications](https://www.alibabacloud.com/help/en/mps/receive-message-notifications/?spm=a2c63.p38356.0.0.b48576d2jxNSca).
	//
	// example:
	//
	// 88c6ca184c0e432bbf5b665e2a15****
	PipelineId           *string `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The custom user data. It can contain letters, digits, and hyphens (-), and cannot start with a special character. The maximum length is 1,024 bytes.
	//
	// example:
	//
	// testid-001
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitMediaInfoJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitMediaInfoJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitMediaInfoJobRequest) GetAsync() *bool {
	return s.Async
}

func (s *SubmitMediaInfoJobRequest) GetConfig() *string {
	return s.Config
}

func (s *SubmitMediaInfoJobRequest) GetInput() *string {
	return s.Input
}

func (s *SubmitMediaInfoJobRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *SubmitMediaInfoJobRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *SubmitMediaInfoJobRequest) GetPipelineId() *string {
	return s.PipelineId
}

func (s *SubmitMediaInfoJobRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *SubmitMediaInfoJobRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *SubmitMediaInfoJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitMediaInfoJobRequest) SetAsync(v bool) *SubmitMediaInfoJobRequest {
	s.Async = &v
	return s
}

func (s *SubmitMediaInfoJobRequest) SetConfig(v string) *SubmitMediaInfoJobRequest {
	s.Config = &v
	return s
}

func (s *SubmitMediaInfoJobRequest) SetInput(v string) *SubmitMediaInfoJobRequest {
	s.Input = &v
	return s
}

func (s *SubmitMediaInfoJobRequest) SetOwnerAccount(v string) *SubmitMediaInfoJobRequest {
	s.OwnerAccount = &v
	return s
}

func (s *SubmitMediaInfoJobRequest) SetOwnerId(v int64) *SubmitMediaInfoJobRequest {
	s.OwnerId = &v
	return s
}

func (s *SubmitMediaInfoJobRequest) SetPipelineId(v string) *SubmitMediaInfoJobRequest {
	s.PipelineId = &v
	return s
}

func (s *SubmitMediaInfoJobRequest) SetResourceOwnerAccount(v string) *SubmitMediaInfoJobRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *SubmitMediaInfoJobRequest) SetResourceOwnerId(v int64) *SubmitMediaInfoJobRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *SubmitMediaInfoJobRequest) SetUserData(v string) *SubmitMediaInfoJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitMediaInfoJobRequest) Validate() error {
	return dara.Validate(s)
}
