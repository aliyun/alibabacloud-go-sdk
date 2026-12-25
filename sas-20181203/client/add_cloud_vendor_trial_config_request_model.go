// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddCloudVendorTrialConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuthId(v int64) *AddCloudVendorTrialConfigRequest
	GetAuthId() *int64
	SetAuthInfo(v string) *AddCloudVendorTrialConfigRequest
	GetAuthInfo() *string
	SetResourceDirectoryAccountId(v int64) *AddCloudVendorTrialConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetVendor(v string) *AddCloudVendorTrialConfigRequest
	GetVendor() *string
}

type AddCloudVendorTrialConfigRequest struct {
	// The unique ID of the AccessKey.
	//
	// > You can call the [DescribeCloudVendorAccountAKList](~~DescribeCloudVendorAccountAKList~~) operation to obtain the AuthId.
	//
	// > -
	//
	// This parameter is required.
	//
	// example:
	//
	// 2363
	AuthId *int64 `json:"AuthId,omitempty" xml:"AuthId,omitempty"`
	// The multi-cloud configuration information:
	//
	// - *AWS*: Specify the sqsQueueName and sqsRegion parameters.
	//
	// - *Tencent Cloud*: Specify the kafkaUserName, kafkaBootstrapServers, and kafkaTopic parameters.
	//
	// This parameter is required.
	//
	// example:
	//
	// {\"sqsRegion\":\"us-west-2\",\"sqsQueueName\":\"****\"}
	AuthInfo *string `json:"AuthInfo,omitempty" xml:"AuthInfo,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The cloud asset vendor. Valid values:
	//
	// - **Tencent**: Tencent Cloud
	//
	// - **HUAWEICLOUD**: HUAWEI CLOUD
	//
	// - **Azure**: Azure
	//
	// - **AWS**: AWS
	//
	// - **VOLCENGINE**: Volcengine
	//
	// - **google**: Google Cloud
	//
	// - **CHAITIN**: Chaitin Tech
	//
	// - **FORTINET**: Fortinet
	//
	// - **THREATBOOK**: ThreatBook
	//
	// This parameter is required.
	//
	// example:
	//
	// Tencent
	Vendor *string `json:"Vendor,omitempty" xml:"Vendor,omitempty"`
}

func (s AddCloudVendorTrialConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s AddCloudVendorTrialConfigRequest) GoString() string {
	return s.String()
}

func (s *AddCloudVendorTrialConfigRequest) GetAuthId() *int64 {
	return s.AuthId
}

func (s *AddCloudVendorTrialConfigRequest) GetAuthInfo() *string {
	return s.AuthInfo
}

func (s *AddCloudVendorTrialConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *AddCloudVendorTrialConfigRequest) GetVendor() *string {
	return s.Vendor
}

func (s *AddCloudVendorTrialConfigRequest) SetAuthId(v int64) *AddCloudVendorTrialConfigRequest {
	s.AuthId = &v
	return s
}

func (s *AddCloudVendorTrialConfigRequest) SetAuthInfo(v string) *AddCloudVendorTrialConfigRequest {
	s.AuthInfo = &v
	return s
}

func (s *AddCloudVendorTrialConfigRequest) SetResourceDirectoryAccountId(v int64) *AddCloudVendorTrialConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *AddCloudVendorTrialConfigRequest) SetVendor(v string) *AddCloudVendorTrialConfigRequest {
	s.Vendor = &v
	return s
}

func (s *AddCloudVendorTrialConfigRequest) Validate() error {
	return dara.Validate(s)
}
