// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeKeyContentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetKeyId(v string) *DescribeKeyContentRequest
	GetKeyId() *string
}

type DescribeKeyContentRequest struct {
	// The ID of the API key to query.
	//
	// example:
	//
	// ak-xxxxxxxxxxxxxxxxx
	KeyId *string `json:"KeyId,omitempty" xml:"KeyId,omitempty"`
}

func (s DescribeKeyContentRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeKeyContentRequest) GoString() string {
	return s.String()
}

func (s *DescribeKeyContentRequest) GetKeyId() *string {
	return s.KeyId
}

func (s *DescribeKeyContentRequest) SetKeyId(v string) *DescribeKeyContentRequest {
	s.KeyId = &v
	return s
}

func (s *DescribeKeyContentRequest) Validate() error {
	return dara.Validate(s)
}
