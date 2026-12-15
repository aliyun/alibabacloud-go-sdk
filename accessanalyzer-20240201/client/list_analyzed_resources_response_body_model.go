// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAnalyzedResourcesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzedResources(v []*ListAnalyzedResourcesResponseBodyAnalyzedResources) *ListAnalyzedResourcesResponseBody
	GetAnalyzedResources() []*ListAnalyzedResourcesResponseBodyAnalyzedResources
	SetNextToken(v string) *ListAnalyzedResourcesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListAnalyzedResourcesResponseBody
	GetRequestId() *string
}

type ListAnalyzedResourcesResponseBody struct {
	// The list of analyzed resources.
	AnalyzedResources []*ListAnalyzedResourcesResponseBodyAnalyzedResources `json:"AnalyzedResources,omitempty" xml:"AnalyzedResources,omitempty" type:"Repeated"`
	// The pagination token.
	//
	// example:
	//
	// eyJpbmRleCI6IjIifQ==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-7890-ABCD-EF1234567890
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListAnalyzedResourcesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAnalyzedResourcesResponseBody) GoString() string {
	return s.String()
}

func (s *ListAnalyzedResourcesResponseBody) GetAnalyzedResources() []*ListAnalyzedResourcesResponseBodyAnalyzedResources {
	return s.AnalyzedResources
}

func (s *ListAnalyzedResourcesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAnalyzedResourcesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAnalyzedResourcesResponseBody) SetAnalyzedResources(v []*ListAnalyzedResourcesResponseBodyAnalyzedResources) *ListAnalyzedResourcesResponseBody {
	s.AnalyzedResources = v
	return s
}

func (s *ListAnalyzedResourcesResponseBody) SetNextToken(v string) *ListAnalyzedResourcesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListAnalyzedResourcesResponseBody) SetRequestId(v string) *ListAnalyzedResourcesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAnalyzedResourcesResponseBody) Validate() error {
	if s.AnalyzedResources != nil {
		for _, item := range s.AnalyzedResources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAnalyzedResourcesResponseBodyAnalyzedResources struct {
	// The resource ARN.
	//
	// example:
	//
	// acs:oss:oss-cn-hangzhou:1234567890:my-bucket
	ResourceArn *string `json:"ResourceArn,omitempty" xml:"ResourceArn,omitempty"`
	// The ID of the account that owns the resource.
	//
	// example:
	//
	// 1234567890
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	// The resource type.
	//
	// example:
	//
	// ACS::OSS::Bucket
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
}

func (s ListAnalyzedResourcesResponseBodyAnalyzedResources) String() string {
	return dara.Prettify(s)
}

func (s ListAnalyzedResourcesResponseBodyAnalyzedResources) GoString() string {
	return s.String()
}

func (s *ListAnalyzedResourcesResponseBodyAnalyzedResources) GetResourceArn() *string {
	return s.ResourceArn
}

func (s *ListAnalyzedResourcesResponseBodyAnalyzedResources) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ListAnalyzedResourcesResponseBodyAnalyzedResources) GetResourceType() *string {
	return s.ResourceType
}

func (s *ListAnalyzedResourcesResponseBodyAnalyzedResources) SetResourceArn(v string) *ListAnalyzedResourcesResponseBodyAnalyzedResources {
	s.ResourceArn = &v
	return s
}

func (s *ListAnalyzedResourcesResponseBodyAnalyzedResources) SetResourceOwnerAccount(v string) *ListAnalyzedResourcesResponseBodyAnalyzedResources {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ListAnalyzedResourcesResponseBodyAnalyzedResources) SetResourceType(v string) *ListAnalyzedResourcesResponseBodyAnalyzedResources {
	s.ResourceType = &v
	return s
}

func (s *ListAnalyzedResourcesResponseBodyAnalyzedResources) Validate() error {
	return dara.Validate(s)
}
