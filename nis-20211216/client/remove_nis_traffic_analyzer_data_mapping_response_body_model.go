// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveNisTrafficAnalyzerDataMappingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *RemoveNisTrafficAnalyzerDataMappingResponseBody
	GetRequestId() *string
}

type RemoveNisTrafficAnalyzerDataMappingResponseBody struct {
	// example:
	//
	// 11111111-2222-3333-4444-555555555555
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s RemoveNisTrafficAnalyzerDataMappingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveNisTrafficAnalyzerDataMappingResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveNisTrafficAnalyzerDataMappingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveNisTrafficAnalyzerDataMappingResponseBody) SetRequestId(v string) *RemoveNisTrafficAnalyzerDataMappingResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveNisTrafficAnalyzerDataMappingResponseBody) Validate() error {
	return dara.Validate(s)
}
