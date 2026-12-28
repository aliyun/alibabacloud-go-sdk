// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSiteMonitorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *DeleteSiteMonitorResponseBodyData) *DeleteSiteMonitorResponseBody
	GetData() *DeleteSiteMonitorResponseBodyData
	SetRequestId(v string) *DeleteSiteMonitorResponseBody
	GetRequestId() *string
}

type DeleteSiteMonitorResponseBody struct {
	// The deletion result, which includes the number of site monitoring task records affected by the deletion operation.
	Data *DeleteSiteMonitorResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The ID of the request. You can use this ID to locate call logs and troubleshoot issues.
	//
	// example:
	//
	// 6C4E7D2F-B1A3-4D0B-8F52-94E7A10C6B3D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeleteSiteMonitorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteSiteMonitorResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteSiteMonitorResponseBody) GetData() *DeleteSiteMonitorResponseBodyData {
	return s.Data
}

func (s *DeleteSiteMonitorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteSiteMonitorResponseBody) SetData(v *DeleteSiteMonitorResponseBodyData) *DeleteSiteMonitorResponseBody {
	s.Data = v
	return s
}

func (s *DeleteSiteMonitorResponseBody) SetRequestId(v string) *DeleteSiteMonitorResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteSiteMonitorResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteSiteMonitorResponseBodyData struct {
	// The number of site monitoring task records affected by the deletion operation.
	//
	// example:
	//
	// 1
	Count *int32 `json:"count,omitempty" xml:"count,omitempty"`
}

func (s DeleteSiteMonitorResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DeleteSiteMonitorResponseBodyData) GoString() string {
	return s.String()
}

func (s *DeleteSiteMonitorResponseBodyData) GetCount() *int32 {
	return s.Count
}

func (s *DeleteSiteMonitorResponseBodyData) SetCount(v int32) *DeleteSiteMonitorResponseBodyData {
	s.Count = &v
	return s
}

func (s *DeleteSiteMonitorResponseBodyData) Validate() error {
	return dara.Validate(s)
}
