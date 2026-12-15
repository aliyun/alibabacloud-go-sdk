// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iValidatePolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ValidatePolicyRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ValidatePolicyRequest
	GetNextToken() *string
	SetPolicyDocument(v string) *ValidatePolicyRequest
	GetPolicyDocument() *string
	SetPolicyType(v string) *ValidatePolicyRequest
	GetPolicyType() *string
	SetValidatePolicyResourceType(v string) *ValidatePolicyRequest
	GetValidatePolicyResourceType() *string
}

type ValidatePolicyRequest struct {
	// The maximum number of validation results to return in a single request.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token. Leave this parameter empty for the first request. For subsequent requests, use the NextToken value returned in the previous response.
	//
	// example:
	//
	// eyJpbmRleCI6IjIifQ==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The content of the access policy to validate. The maximum length is 61,440 characters.
	//
	// This parameter is required.
	//
	// if can be null:
	// false
	//
	// example:
	//
	// {
	//
	//     "Version": "1",
	//
	//     "Statement": [{
	//
	//         "Effect": "Allow",
	//
	//         "Action": "ecs:*",
	//
	//         "Resources": "*"
	//
	//     }]
	//
	// }
	PolicyDocument *string `json:"PolicyDocument,omitempty" xml:"PolicyDocument,omitempty"`
	// The policy type.
	//
	// This parameter is required.
	//
	// example:
	//
	// IdentityBasedPolicy
	PolicyType *string `json:"PolicyType,omitempty" xml:"PolicyType,omitempty"`
	// The resource type. This parameter can be specified only when PolicyType is set to ResourceBasedPolicy. This parameter is used for more precise resource policy validation.
	//
	// example:
	//
	// ACS::OSS::Bucket
	ValidatePolicyResourceType *string `json:"ValidatePolicyResourceType,omitempty" xml:"ValidatePolicyResourceType,omitempty"`
}

func (s ValidatePolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s ValidatePolicyRequest) GoString() string {
	return s.String()
}

func (s *ValidatePolicyRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ValidatePolicyRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ValidatePolicyRequest) GetPolicyDocument() *string {
	return s.PolicyDocument
}

func (s *ValidatePolicyRequest) GetPolicyType() *string {
	return s.PolicyType
}

func (s *ValidatePolicyRequest) GetValidatePolicyResourceType() *string {
	return s.ValidatePolicyResourceType
}

func (s *ValidatePolicyRequest) SetMaxResults(v int32) *ValidatePolicyRequest {
	s.MaxResults = &v
	return s
}

func (s *ValidatePolicyRequest) SetNextToken(v string) *ValidatePolicyRequest {
	s.NextToken = &v
	return s
}

func (s *ValidatePolicyRequest) SetPolicyDocument(v string) *ValidatePolicyRequest {
	s.PolicyDocument = &v
	return s
}

func (s *ValidatePolicyRequest) SetPolicyType(v string) *ValidatePolicyRequest {
	s.PolicyType = &v
	return s
}

func (s *ValidatePolicyRequest) SetValidatePolicyResourceType(v string) *ValidatePolicyRequest {
	s.ValidatePolicyResourceType = &v
	return s
}

func (s *ValidatePolicyRequest) Validate() error {
	return dara.Validate(s)
}
