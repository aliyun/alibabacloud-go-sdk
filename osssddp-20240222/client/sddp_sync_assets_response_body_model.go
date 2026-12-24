// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpSyncAssetsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccepted(v bool) *SddpSyncAssetsResponseBody
	GetAccepted() *bool
	SetRequestId(v string) *SddpSyncAssetsResponseBody
	GetRequestId() *string
}

type SddpSyncAssetsResponseBody struct {
	// Indicates whether the asset synchronization request is accepted. A value of true indicates that the synchronization request has been sent and the assets will be updated subsequently.
	Accepted *bool `json:"Accepted,omitempty" xml:"Accepted,omitempty"`
	// The unique identifier of the request, which can be used to query call records.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SddpSyncAssetsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpSyncAssetsResponseBody) GoString() string {
	return s.String()
}

func (s *SddpSyncAssetsResponseBody) GetAccepted() *bool {
	return s.Accepted
}

func (s *SddpSyncAssetsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpSyncAssetsResponseBody) SetAccepted(v bool) *SddpSyncAssetsResponseBody {
	s.Accepted = &v
	return s
}

func (s *SddpSyncAssetsResponseBody) SetRequestId(v string) *SddpSyncAssetsResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpSyncAssetsResponseBody) Validate() error {
	return dara.Validate(s)
}
