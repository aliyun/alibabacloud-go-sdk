// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAnalyzerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteAnalyzerResponseBody
	GetRequestId() *string
}

type DeleteAnalyzerResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// D1936189-2F04-56BE-868F-C06A0417E9EB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteAnalyzerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteAnalyzerResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteAnalyzerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteAnalyzerResponseBody) SetRequestId(v string) *DeleteAnalyzerResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteAnalyzerResponseBody) Validate() error {
	return dara.Validate(s)
}
