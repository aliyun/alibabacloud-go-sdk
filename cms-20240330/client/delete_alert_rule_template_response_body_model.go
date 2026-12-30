// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAlertRuleTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *DeleteAlertRuleTemplateResponseBody
	GetId() *int64
	SetRequestId(v string) *DeleteAlertRuleTemplateResponseBody
	GetRequestId() *string
}

type DeleteAlertRuleTemplateResponseBody struct {
	// The primary key ID of the custom alert rule template passed in the deletion request.
	//
	// example:
	//
	// 12345
	Id *int64 `json:"id,omitempty" xml:"id,omitempty"`
	// Id of the request
	//
	// example:
	//
	// d9dbe3d6-d0af-4e69-8418-2a73bf4efb83
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeleteAlertRuleTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteAlertRuleTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteAlertRuleTemplateResponseBody) GetId() *int64 {
	return s.Id
}

func (s *DeleteAlertRuleTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteAlertRuleTemplateResponseBody) SetId(v int64) *DeleteAlertRuleTemplateResponseBody {
	s.Id = &v
	return s
}

func (s *DeleteAlertRuleTemplateResponseBody) SetRequestId(v string) *DeleteAlertRuleTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteAlertRuleTemplateResponseBody) Validate() error {
	return dara.Validate(s)
}
