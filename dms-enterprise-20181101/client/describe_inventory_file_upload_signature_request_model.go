// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInventoryFileUploadSignatureRequest interface {
	dara.Model
	String() string
	GoString() string
	SetJobToken(v string) *DescribeInventoryFileUploadSignatureRequest
	GetJobToken() *string
}

type DescribeInventoryFileUploadSignatureRequest struct {
	// The idempotency token for the upload directory. You can pass an inventory task draft ID or a client-generated UUID. If not specified, the server generates a random directory.
	//
	// example:
	//
	// inventory-draft-20260613
	JobToken *string `json:"JobToken,omitempty" xml:"JobToken,omitempty"`
}

func (s DescribeInventoryFileUploadSignatureRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeInventoryFileUploadSignatureRequest) GoString() string {
	return s.String()
}

func (s *DescribeInventoryFileUploadSignatureRequest) GetJobToken() *string {
	return s.JobToken
}

func (s *DescribeInventoryFileUploadSignatureRequest) SetJobToken(v string) *DescribeInventoryFileUploadSignatureRequest {
	s.JobToken = &v
	return s
}

func (s *DescribeInventoryFileUploadSignatureRequest) Validate() error {
	return dara.Validate(s)
}
