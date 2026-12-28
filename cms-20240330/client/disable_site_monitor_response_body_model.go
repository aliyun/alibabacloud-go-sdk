// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableSiteMonitorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *DisableSiteMonitorResponseBodyData) *DisableSiteMonitorResponseBody
	GetData() *DisableSiteMonitorResponseBodyData
	SetRequestId(v string) *DisableSiteMonitorResponseBody
	GetRequestId() *string
}

type DisableSiteMonitorResponseBody struct {
	// The result of disabling the site monitoring task, including the number of task records updated by this operation.
	Data *DisableSiteMonitorResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// 3B817A2E-6D54-4AC8-9D7B-2ACF5E71480C
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DisableSiteMonitorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DisableSiteMonitorResponseBody) GoString() string {
	return s.String()
}

func (s *DisableSiteMonitorResponseBody) GetData() *DisableSiteMonitorResponseBodyData {
	return s.Data
}

func (s *DisableSiteMonitorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DisableSiteMonitorResponseBody) SetData(v *DisableSiteMonitorResponseBodyData) *DisableSiteMonitorResponseBody {
	s.Data = v
	return s
}

func (s *DisableSiteMonitorResponseBody) SetRequestId(v string) *DisableSiteMonitorResponseBody {
	s.RequestId = &v
	return s
}

func (s *DisableSiteMonitorResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DisableSiteMonitorResponseBodyData struct {
	// The number of site monitoring task records updated by this disable operation.
	//
	// example:
	//
	// 1
	Count *int32 `json:"count,omitempty" xml:"count,omitempty"`
}

func (s DisableSiteMonitorResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DisableSiteMonitorResponseBodyData) GoString() string {
	return s.String()
}

func (s *DisableSiteMonitorResponseBodyData) GetCount() *int32 {
	return s.Count
}

func (s *DisableSiteMonitorResponseBodyData) SetCount(v int32) *DisableSiteMonitorResponseBodyData {
	s.Count = &v
	return s
}

func (s *DisableSiteMonitorResponseBodyData) Validate() error {
	return dara.Validate(s)
}
