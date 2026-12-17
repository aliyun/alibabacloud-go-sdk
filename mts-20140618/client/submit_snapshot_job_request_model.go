// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitSnapshotJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInput(v string) *SubmitSnapshotJobRequest
	GetInput() *string
	SetOwnerAccount(v string) *SubmitSnapshotJobRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *SubmitSnapshotJobRequest
	GetOwnerId() *int64
	SetPipelineId(v string) *SubmitSnapshotJobRequest
	GetPipelineId() *string
	SetResourceOwnerAccount(v string) *SubmitSnapshotJobRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *SubmitSnapshotJobRequest
	GetResourceOwnerId() *int64
	SetSnapshotConfig(v string) *SubmitSnapshotJobRequest
	GetSnapshotConfig() *string
	SetUserData(v string) *SubmitSnapshotJobRequest
	GetUserData() *string
}

type SubmitSnapshotJobRequest struct {
	// The job input. For more information, see [Input details](~~29253#section-f3p-d24-y2b~~).
	//
	// > - In ApsaraVideo Media Processing API operations, the Object parameter must be [URL-encoded](https://help.aliyun.com/document_detail/423796.html) based on UTF-8.
	//
	//    - The OSS region must be the same as the region where MPS resides.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"Bucket":"example-bucket","Location":"example-location","Object":"example%2Ftest.flv"}
	Input        *string `json:"Input,omitempty" xml:"Input,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The MPS queue ID. For more information, see [Terms](https://help.aliyun.com/document_detail/29197.html).
	//
	// - Valid values: You can query and create MPS queues by choosing **Global Settings*	- > **MPS queues*	- in the [MPS console](https://mps.console.aliyun.com/overview).
	//
	// - If you require asynchronous notifications, attach an MNS message to the MPS queue. For more information, see <props="china">[accept message notifications](https://help.aliyun.com/document_detail/42618.html)<props="intl">[accept message notifications](https://www.alibabacloud.com/help/zh/apsaravideo-for-media-processing/latest/receive-message-notifications).
	//
	// example:
	//
	// dd3dae411e704030b921e52698e5****
	PipelineId           *string `json:"PipelineId,omitempty" xml:"PipelineId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The snapshot configuration. For more information, see [SnapshotConfig parameters](~~29253#section-zh2-324-y2b~~).
	//
	// This parameter is required.
	//
	// example:
	//
	// {"OutputFile":{"Bucket":"example-001","Location":"example-location","Object":"{Count}.jpg"},"Time":"5","Num":"10","Interval":"20"}
	SnapshotConfig *string `json:"SnapshotConfig,omitempty" xml:"SnapshotConfig,omitempty"`
	// The custom user data. The value can contain Chinese and English characters, digits, and hyphens (-), and cannot start with a special character. The maximum length is 1,024 bytes.
	//
	// example:
	//
	// testid-001
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitSnapshotJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitSnapshotJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitSnapshotJobRequest) GetInput() *string {
	return s.Input
}

func (s *SubmitSnapshotJobRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *SubmitSnapshotJobRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *SubmitSnapshotJobRequest) GetPipelineId() *string {
	return s.PipelineId
}

func (s *SubmitSnapshotJobRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *SubmitSnapshotJobRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *SubmitSnapshotJobRequest) GetSnapshotConfig() *string {
	return s.SnapshotConfig
}

func (s *SubmitSnapshotJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitSnapshotJobRequest) SetInput(v string) *SubmitSnapshotJobRequest {
	s.Input = &v
	return s
}

func (s *SubmitSnapshotJobRequest) SetOwnerAccount(v string) *SubmitSnapshotJobRequest {
	s.OwnerAccount = &v
	return s
}

func (s *SubmitSnapshotJobRequest) SetOwnerId(v int64) *SubmitSnapshotJobRequest {
	s.OwnerId = &v
	return s
}

func (s *SubmitSnapshotJobRequest) SetPipelineId(v string) *SubmitSnapshotJobRequest {
	s.PipelineId = &v
	return s
}

func (s *SubmitSnapshotJobRequest) SetResourceOwnerAccount(v string) *SubmitSnapshotJobRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *SubmitSnapshotJobRequest) SetResourceOwnerId(v int64) *SubmitSnapshotJobRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *SubmitSnapshotJobRequest) SetSnapshotConfig(v string) *SubmitSnapshotJobRequest {
	s.SnapshotConfig = &v
	return s
}

func (s *SubmitSnapshotJobRequest) SetUserData(v string) *SubmitSnapshotJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitSnapshotJobRequest) Validate() error {
	return dara.Validate(s)
}
