// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageRepoCriteriaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeImageRepoCriteriaRequest
	GetResourceDirectoryAccountId() *int64
	SetValue(v string) *DescribeImageRepoCriteriaRequest
	GetValue() *string
}

type DescribeImageRepoCriteriaRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The search value for the image repository.
	//
	// > This parameter supports fuzzy search for image IDs, tags, image instance IDs, image repository names, image repository namespaces, image repository IDs, image repository regions, digests, and image repository types.
	//
	// example:
	//
	// 2.0.2
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeImageRepoCriteriaRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageRepoCriteriaRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageRepoCriteriaRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeImageRepoCriteriaRequest) GetValue() *string {
	return s.Value
}

func (s *DescribeImageRepoCriteriaRequest) SetResourceDirectoryAccountId(v int64) *DescribeImageRepoCriteriaRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeImageRepoCriteriaRequest) SetValue(v string) *DescribeImageRepoCriteriaRequest {
	s.Value = &v
	return s
}

func (s *DescribeImageRepoCriteriaRequest) Validate() error {
	return dara.Validate(s)
}
