// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAlertRulesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v int32) *DeleteAlertRulesResponseBody
	GetData() *int32
	SetRequestId(v string) *DeleteAlertRulesResponseBody
	GetRequestId() *string
}

type DeleteAlertRulesResponseBody struct {
	// The number of deleted rules.
	//
	// example:
	//
	// 3
	Data *int32 `json:"data,omitempty" xml:"data,omitempty"`
	// The request ID.
	//
	// example:
	//
	// AF67585B-C3BD-5471-80D1-E933CC4751D1
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeleteAlertRulesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteAlertRulesResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteAlertRulesResponseBody) GetData() *int32 {
	return s.Data
}

func (s *DeleteAlertRulesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteAlertRulesResponseBody) SetData(v int32) *DeleteAlertRulesResponseBody {
	s.Data = &v
	return s
}

func (s *DeleteAlertRulesResponseBody) SetRequestId(v string) *DeleteAlertRulesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteAlertRulesResponseBody) Validate() error {
	return dara.Validate(s)
}
