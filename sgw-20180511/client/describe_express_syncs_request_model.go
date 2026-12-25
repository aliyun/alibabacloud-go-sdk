// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeExpressSyncsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *DescribeExpressSyncsRequest
	GetBucketName() *string
	SetBucketPrefix(v string) *DescribeExpressSyncsRequest
	GetBucketPrefix() *string
	SetSecurityToken(v string) *DescribeExpressSyncsRequest
	GetSecurityToken() *string
}

type DescribeExpressSyncsRequest struct {
	// The name of the bucket. If this parameter is not specified, all express synchronization groups under the user are queried by default.
	//
	// example:
	//
	// sgw****
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The subdirectory of the bucket. If this parameter is not specified, the express synchronization groups of the bucket are queried. If an empty string is passed, the express synchronization groups in the root directory of the bucket are queried by default.
	//
	// > Scenarios where the bucket name is empty and only the bucket subdirectory is queried are not supported.
	//
	// example:
	//
	// test****
	BucketPrefix  *string `json:"BucketPrefix,omitempty" xml:"BucketPrefix,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeExpressSyncsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeExpressSyncsRequest) GoString() string {
	return s.String()
}

func (s *DescribeExpressSyncsRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *DescribeExpressSyncsRequest) GetBucketPrefix() *string {
	return s.BucketPrefix
}

func (s *DescribeExpressSyncsRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeExpressSyncsRequest) SetBucketName(v string) *DescribeExpressSyncsRequest {
	s.BucketName = &v
	return s
}

func (s *DescribeExpressSyncsRequest) SetBucketPrefix(v string) *DescribeExpressSyncsRequest {
	s.BucketPrefix = &v
	return s
}

func (s *DescribeExpressSyncsRequest) SetSecurityToken(v string) *DescribeExpressSyncsRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeExpressSyncsRequest) Validate() error {
	return dara.Validate(s)
}
