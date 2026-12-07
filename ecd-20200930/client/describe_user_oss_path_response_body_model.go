// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUserOssPathResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOssPath(v string) *DescribeUserOssPathResponseBody
	GetOssPath() *string
	SetRequestId(v string) *DescribeUserOssPathResponseBody
	GetRequestId() *string
}

type DescribeUserOssPathResponseBody struct {
	// The OSS path associated with the current user by Elastic Desktop Service.
	//
	// example:
	//
	// oss://example-bucket
	OssPath *string `json:"OssPath,omitempty" xml:"OssPath,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeUserOssPathResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeUserOssPathResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeUserOssPathResponseBody) GetOssPath() *string {
	return s.OssPath
}

func (s *DescribeUserOssPathResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeUserOssPathResponseBody) SetOssPath(v string) *DescribeUserOssPathResponseBody {
	s.OssPath = &v
	return s
}

func (s *DescribeUserOssPathResponseBody) SetRequestId(v string) *DescribeUserOssPathResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeUserOssPathResponseBody) Validate() error {
	return dara.Validate(s)
}
