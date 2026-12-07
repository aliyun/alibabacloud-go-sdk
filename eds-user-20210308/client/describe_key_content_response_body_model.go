// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeKeyContentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetApiKey(v string) *DescribeKeyContentResponseBody
	GetApiKey() *string
	SetRequestId(v string) *DescribeKeyContentResponseBody
	GetRequestId() *string
}

type DescribeKeyContentResponseBody struct {
	// The API key associated with the ID.
	//
	// example:
	//
	// akm-xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	ApiKey *string `json:"ApiKey,omitempty" xml:"ApiKey,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeKeyContentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeKeyContentResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeKeyContentResponseBody) GetApiKey() *string {
	return s.ApiKey
}

func (s *DescribeKeyContentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeKeyContentResponseBody) SetApiKey(v string) *DescribeKeyContentResponseBody {
	s.ApiKey = &v
	return s
}

func (s *DescribeKeyContentResponseBody) SetRequestId(v string) *DescribeKeyContentResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeKeyContentResponseBody) Validate() error {
	return dara.Validate(s)
}
