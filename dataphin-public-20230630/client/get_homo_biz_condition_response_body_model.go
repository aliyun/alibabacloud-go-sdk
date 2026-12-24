// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetHomoBizConditionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetHomoBizConditionResponseBody
	GetCode() *string
	SetData(v *GetHomoBizConditionResponseBodyData) *GetHomoBizConditionResponseBody
	GetData() *GetHomoBizConditionResponseBodyData
	SetHttpStatusCode(v int32) *GetHomoBizConditionResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetHomoBizConditionResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetHomoBizConditionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetHomoBizConditionResponseBody
	GetSuccess() *bool
}

type GetHomoBizConditionResponseBody struct {
	// The error code. A value of OK indicates that the request is normal.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The query result of homogenous business conditions, which includes business condition groups divided by source logical table.
	Data *GetHomoBizConditionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The HTTP status code returned by the backend.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 75DD06F8-1661-5A6E-B0A6-7E23133BDC60
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetHomoBizConditionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetHomoBizConditionResponseBody) GoString() string {
	return s.String()
}

func (s *GetHomoBizConditionResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetHomoBizConditionResponseBody) GetData() *GetHomoBizConditionResponseBodyData {
	return s.Data
}

func (s *GetHomoBizConditionResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetHomoBizConditionResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetHomoBizConditionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetHomoBizConditionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetHomoBizConditionResponseBody) SetCode(v string) *GetHomoBizConditionResponseBody {
	s.Code = &v
	return s
}

func (s *GetHomoBizConditionResponseBody) SetData(v *GetHomoBizConditionResponseBodyData) *GetHomoBizConditionResponseBody {
	s.Data = v
	return s
}

func (s *GetHomoBizConditionResponseBody) SetHttpStatusCode(v int32) *GetHomoBizConditionResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetHomoBizConditionResponseBody) SetMessage(v string) *GetHomoBizConditionResponseBody {
	s.Message = &v
	return s
}

func (s *GetHomoBizConditionResponseBody) SetRequestId(v string) *GetHomoBizConditionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetHomoBizConditionResponseBody) SetSuccess(v bool) *GetHomoBizConditionResponseBody {
	s.Success = &v
	return s
}

func (s *GetHomoBizConditionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetHomoBizConditionResponseBodyData struct {
	// The homogenous business condition groups divided by source logical table.
	DerivedBizConditionGroups []*GetHomoBizConditionResponseBodyDataDerivedBizConditionGroups `json:"DerivedBizConditionGroups,omitempty" xml:"DerivedBizConditionGroups,omitempty" type:"Repeated"`
}

func (s GetHomoBizConditionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetHomoBizConditionResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetHomoBizConditionResponseBodyData) GetDerivedBizConditionGroups() []*GetHomoBizConditionResponseBodyDataDerivedBizConditionGroups {
	return s.DerivedBizConditionGroups
}

func (s *GetHomoBizConditionResponseBodyData) SetDerivedBizConditionGroups(v []*GetHomoBizConditionResponseBodyDataDerivedBizConditionGroups) *GetHomoBizConditionResponseBodyData {
	s.DerivedBizConditionGroups = v
	return s
}

func (s *GetHomoBizConditionResponseBodyData) Validate() error {
	if s.DerivedBizConditionGroups != nil {
		for _, item := range s.DerivedBizConditionGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetHomoBizConditionResponseBodyDataDerivedBizConditionGroups struct {
	// The name of the source table.
	//
	// example:
	//
	// fct_c21c3ac0af
	GroupKey *string `json:"GroupKey,omitempty" xml:"GroupKey,omitempty"`
	// The list of homogenous business condition IDs corresponding to the current source logical table.
	Ids []*int64 `json:"Ids,omitempty" xml:"Ids,omitempty" type:"Repeated"`
}

func (s GetHomoBizConditionResponseBodyDataDerivedBizConditionGroups) String() string {
	return dara.Prettify(s)
}

func (s GetHomoBizConditionResponseBodyDataDerivedBizConditionGroups) GoString() string {
	return s.String()
}

func (s *GetHomoBizConditionResponseBodyDataDerivedBizConditionGroups) GetGroupKey() *string {
	return s.GroupKey
}

func (s *GetHomoBizConditionResponseBodyDataDerivedBizConditionGroups) GetIds() []*int64 {
	return s.Ids
}

func (s *GetHomoBizConditionResponseBodyDataDerivedBizConditionGroups) SetGroupKey(v string) *GetHomoBizConditionResponseBodyDataDerivedBizConditionGroups {
	s.GroupKey = &v
	return s
}

func (s *GetHomoBizConditionResponseBodyDataDerivedBizConditionGroups) SetIds(v []*int64) *GetHomoBizConditionResponseBodyDataDerivedBizConditionGroups {
	s.Ids = v
	return s
}

func (s *GetHomoBizConditionResponseBodyDataDerivedBizConditionGroups) Validate() error {
	return dara.Validate(s)
}
