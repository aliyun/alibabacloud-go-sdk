// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeIdcAssetCriteriaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeIdcAssetCriteriaRequest
	GetResourceDirectoryAccountId() *int64
	SetStatus(v int32) *DescribeIdcAssetCriteriaRequest
	GetStatus() *int32
	SetValue(v string) *DescribeIdcAssetCriteriaRequest
	GetValue() *string
}

type DescribeIdcAssetCriteriaRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// Indicates whether the corresponding IP address is valid. Valid values:
	//
	// - **0**: Valid.
	//
	// - **1**: Ignored.
	//
	// - **2**: Invalid.
	//
	// - **3**: Expired.
	//
	// - **4**: The probe does not exist.
	//
	// example:
	//
	// 0
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The fuzzy match value entered when querying assets.
	//
	// example:
	//
	// testwww
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeIdcAssetCriteriaRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeIdcAssetCriteriaRequest) GoString() string {
	return s.String()
}

func (s *DescribeIdcAssetCriteriaRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeIdcAssetCriteriaRequest) GetStatus() *int32 {
	return s.Status
}

func (s *DescribeIdcAssetCriteriaRequest) GetValue() *string {
	return s.Value
}

func (s *DescribeIdcAssetCriteriaRequest) SetResourceDirectoryAccountId(v int64) *DescribeIdcAssetCriteriaRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeIdcAssetCriteriaRequest) SetStatus(v int32) *DescribeIdcAssetCriteriaRequest {
	s.Status = &v
	return s
}

func (s *DescribeIdcAssetCriteriaRequest) SetValue(v string) *DescribeIdcAssetCriteriaRequest {
	s.Value = &v
	return s
}

func (s *DescribeIdcAssetCriteriaRequest) Validate() error {
	return dara.Validate(s)
}
