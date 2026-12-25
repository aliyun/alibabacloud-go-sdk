// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeExpressSyncSharesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeExpressSyncSharesResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeExpressSyncSharesResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeExpressSyncSharesResponseBody
	GetRequestId() *string
	SetShares(v *DescribeExpressSyncSharesResponseBodyShares) *DescribeExpressSyncSharesResponseBody
	GetShares() *DescribeExpressSyncSharesResponseBodyShares
	SetSuccess(v bool) *DescribeExpressSyncSharesResponseBody
	GetSuccess() *bool
}

type DescribeExpressSyncSharesResponseBody struct {
	// The status code. A status code of 200 indicates that the request was successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// EA258616-36AD-4609-A0A6-2B17C28CBF88
	RequestId *string                                      `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Shares    *DescribeExpressSyncSharesResponseBodyShares `json:"Shares,omitempty" xml:"Shares,omitempty" type:"Struct"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeExpressSyncSharesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeExpressSyncSharesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeExpressSyncSharesResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeExpressSyncSharesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeExpressSyncSharesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeExpressSyncSharesResponseBody) GetShares() *DescribeExpressSyncSharesResponseBodyShares {
	return s.Shares
}

func (s *DescribeExpressSyncSharesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeExpressSyncSharesResponseBody) SetCode(v string) *DescribeExpressSyncSharesResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeExpressSyncSharesResponseBody) SetMessage(v string) *DescribeExpressSyncSharesResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeExpressSyncSharesResponseBody) SetRequestId(v string) *DescribeExpressSyncSharesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeExpressSyncSharesResponseBody) SetShares(v *DescribeExpressSyncSharesResponseBodyShares) *DescribeExpressSyncSharesResponseBody {
	s.Shares = v
	return s
}

func (s *DescribeExpressSyncSharesResponseBody) SetSuccess(v bool) *DescribeExpressSyncSharesResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeExpressSyncSharesResponseBody) Validate() error {
	if s.Shares != nil {
		if err := s.Shares.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeExpressSyncSharesResponseBodyShares struct {
	Share []*DescribeExpressSyncSharesResponseBodySharesShare `json:"Share,omitempty" xml:"Share,omitempty" type:"Repeated"`
}

func (s DescribeExpressSyncSharesResponseBodyShares) String() string {
	return dara.Prettify(s)
}

func (s DescribeExpressSyncSharesResponseBodyShares) GoString() string {
	return s.String()
}

func (s *DescribeExpressSyncSharesResponseBodyShares) GetShare() []*DescribeExpressSyncSharesResponseBodySharesShare {
	return s.Share
}

func (s *DescribeExpressSyncSharesResponseBodyShares) SetShare(v []*DescribeExpressSyncSharesResponseBodySharesShare) *DescribeExpressSyncSharesResponseBodyShares {
	s.Share = v
	return s
}

func (s *DescribeExpressSyncSharesResponseBodyShares) Validate() error {
	if s.Share != nil {
		for _, item := range s.Share {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeExpressSyncSharesResponseBodySharesShare struct {
	ExpressSyncId    *string `json:"ExpressSyncId,omitempty" xml:"ExpressSyncId,omitempty"`
	ExpressSyncState *string `json:"ExpressSyncState,omitempty" xml:"ExpressSyncState,omitempty"`
	GatewayId        *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	GatewayName      *string `json:"GatewayName,omitempty" xml:"GatewayName,omitempty"`
	GatewayRegion    *string `json:"GatewayRegion,omitempty" xml:"GatewayRegion,omitempty"`
	MnsQueue         *string `json:"MnsQueue,omitempty" xml:"MnsQueue,omitempty"`
	ShareName        *string `json:"ShareName,omitempty" xml:"ShareName,omitempty"`
	StorageBundleId  *string `json:"StorageBundleId,omitempty" xml:"StorageBundleId,omitempty"`
	SyncProgress     *int32  `json:"SyncProgress,omitempty" xml:"SyncProgress,omitempty"`
}

func (s DescribeExpressSyncSharesResponseBodySharesShare) String() string {
	return dara.Prettify(s)
}

func (s DescribeExpressSyncSharesResponseBodySharesShare) GoString() string {
	return s.String()
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) GetExpressSyncId() *string {
	return s.ExpressSyncId
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) GetExpressSyncState() *string {
	return s.ExpressSyncState
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) GetGatewayName() *string {
	return s.GatewayName
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) GetGatewayRegion() *string {
	return s.GatewayRegion
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) GetMnsQueue() *string {
	return s.MnsQueue
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) GetShareName() *string {
	return s.ShareName
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) GetStorageBundleId() *string {
	return s.StorageBundleId
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) GetSyncProgress() *int32 {
	return s.SyncProgress
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) SetExpressSyncId(v string) *DescribeExpressSyncSharesResponseBodySharesShare {
	s.ExpressSyncId = &v
	return s
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) SetExpressSyncState(v string) *DescribeExpressSyncSharesResponseBodySharesShare {
	s.ExpressSyncState = &v
	return s
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) SetGatewayId(v string) *DescribeExpressSyncSharesResponseBodySharesShare {
	s.GatewayId = &v
	return s
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) SetGatewayName(v string) *DescribeExpressSyncSharesResponseBodySharesShare {
	s.GatewayName = &v
	return s
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) SetGatewayRegion(v string) *DescribeExpressSyncSharesResponseBodySharesShare {
	s.GatewayRegion = &v
	return s
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) SetMnsQueue(v string) *DescribeExpressSyncSharesResponseBodySharesShare {
	s.MnsQueue = &v
	return s
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) SetShareName(v string) *DescribeExpressSyncSharesResponseBodySharesShare {
	s.ShareName = &v
	return s
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) SetStorageBundleId(v string) *DescribeExpressSyncSharesResponseBodySharesShare {
	s.StorageBundleId = &v
	return s
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) SetSyncProgress(v int32) *DescribeExpressSyncSharesResponseBodySharesShare {
	s.SyncProgress = &v
	return s
}

func (s *DescribeExpressSyncSharesResponseBodySharesShare) Validate() error {
	return dara.Validate(s)
}
