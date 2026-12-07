// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUserOssPathResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOssPath(v string) *CreateUserOssPathResponseBody
	GetOssPath() *string
	SetRequestId(v string) *CreateUserOssPathResponseBody
	GetRequestId() *string
}

type CreateUserOssPathResponseBody struct {
	// The Object Storage Service (OSS) path created for the user.
	//
	// example:
	//
	// oss://example-bucket
	OssPath *string `json:"OssPath,omitempty" xml:"OssPath,omitempty"`
	// The unique identifier of the request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateUserOssPathResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateUserOssPathResponseBody) GoString() string {
	return s.String()
}

func (s *CreateUserOssPathResponseBody) GetOssPath() *string {
	return s.OssPath
}

func (s *CreateUserOssPathResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateUserOssPathResponseBody) SetOssPath(v string) *CreateUserOssPathResponseBody {
	s.OssPath = &v
	return s
}

func (s *CreateUserOssPathResponseBody) SetRequestId(v string) *CreateUserOssPathResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateUserOssPathResponseBody) Validate() error {
	return dara.Validate(s)
}
