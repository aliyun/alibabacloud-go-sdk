// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListReceiversResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetNextPageToken(v string) *ListReceiversResponseBody
	GetNextPageToken() *string
	SetReceivers(v []*Receiver) *ListReceiversResponseBody
	GetReceivers() []*Receiver
}

type ListReceiversResponseBody struct {
	// The pagination token used to retrieve the next page of data. A null value indicates that the current page is the last page of results.
	//
	// example:
	//
	// ""
	NextPageToken *string `json:"nextPageToken,omitempty" xml:"nextPageToken,omitempty"`
	// The list of recipients.
	Receivers []*Receiver `json:"receivers,omitempty" xml:"receivers,omitempty" type:"Repeated"`
}

func (s ListReceiversResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListReceiversResponseBody) GoString() string {
	return s.String()
}

func (s *ListReceiversResponseBody) GetNextPageToken() *string {
	return s.NextPageToken
}

func (s *ListReceiversResponseBody) GetReceivers() []*Receiver {
	return s.Receivers
}

func (s *ListReceiversResponseBody) SetNextPageToken(v string) *ListReceiversResponseBody {
	s.NextPageToken = &v
	return s
}

func (s *ListReceiversResponseBody) SetReceivers(v []*Receiver) *ListReceiversResponseBody {
	s.Receivers = v
	return s
}

func (s *ListReceiversResponseBody) Validate() error {
	if s.Receivers != nil {
		for _, item := range s.Receivers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
