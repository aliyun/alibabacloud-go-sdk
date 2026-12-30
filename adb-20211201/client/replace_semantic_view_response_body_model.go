// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReplaceSemanticViewResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ReplaceSemanticViewResponseBody
	GetRequestId() *string
}

type ReplaceSemanticViewResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 1AD222E9-E606-4A42-BF6D-8A4442913CEF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ReplaceSemanticViewResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ReplaceSemanticViewResponseBody) GoString() string {
	return s.String()
}

func (s *ReplaceSemanticViewResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ReplaceSemanticViewResponseBody) SetRequestId(v string) *ReplaceSemanticViewResponseBody {
	s.RequestId = &v
	return s
}

func (s *ReplaceSemanticViewResponseBody) Validate() error {
	return dara.Validate(s)
}
