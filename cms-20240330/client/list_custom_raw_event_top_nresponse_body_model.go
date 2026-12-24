// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCustomRawEventTopNResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEventList(v []*string) *ListCustomRawEventTopNResponseBody
	GetEventList() []*string
	SetRequestId(v string) *ListCustomRawEventTopNResponseBody
	GetRequestId() *string
}

type ListCustomRawEventTopNResponseBody struct {
	// The list of the most recent raw events reported for the custom event integration, sorted by receive time in descending order.
	EventList []*string `json:"eventList,omitempty" xml:"eventList,omitempty" type:"Repeated"`
	// Id of the request
	//
	// example:
	//
	// cms_1234567890ab4cde8f0123456789abcd
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListCustomRawEventTopNResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListCustomRawEventTopNResponseBody) GoString() string {
	return s.String()
}

func (s *ListCustomRawEventTopNResponseBody) GetEventList() []*string {
	return s.EventList
}

func (s *ListCustomRawEventTopNResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCustomRawEventTopNResponseBody) SetEventList(v []*string) *ListCustomRawEventTopNResponseBody {
	s.EventList = v
	return s
}

func (s *ListCustomRawEventTopNResponseBody) SetRequestId(v string) *ListCustomRawEventTopNResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListCustomRawEventTopNResponseBody) Validate() error {
	return dara.Validate(s)
}
