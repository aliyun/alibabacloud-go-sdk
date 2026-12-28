// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iIgnoreIdcProbeScanResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIgnoreAction(v int32) *IgnoreIdcProbeScanResultRequest
	GetIgnoreAction() *int32
	SetResourceDirectoryAccountId(v int64) *IgnoreIdcProbeScanResultRequest
	GetResourceDirectoryAccountId() *int64
	SetScanResultIds(v string) *IgnoreIdcProbeScanResultRequest
	GetScanResultIds() *string
}

type IgnoreIdcProbeScanResultRequest struct {
	// Specifies the operation to perform. Valid values:
	//
	// - **1**: Whitelist.
	//
	// - **2**: Ignore.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	IgnoreAction *int32 `json:"IgnoreAction,omitempty" xml:"IgnoreAction,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The IDs of the scan results. Separate multiple IDs with commas (,).
	//
	// > Call the [DescribeIdcProbeScanResultList](~~DescribeIdcProbeScanResultList~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 332098932,332098964,332098963
	ScanResultIds *string `json:"ScanResultIds,omitempty" xml:"ScanResultIds,omitempty"`
}

func (s IgnoreIdcProbeScanResultRequest) String() string {
	return dara.Prettify(s)
}

func (s IgnoreIdcProbeScanResultRequest) GoString() string {
	return s.String()
}

func (s *IgnoreIdcProbeScanResultRequest) GetIgnoreAction() *int32 {
	return s.IgnoreAction
}

func (s *IgnoreIdcProbeScanResultRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *IgnoreIdcProbeScanResultRequest) GetScanResultIds() *string {
	return s.ScanResultIds
}

func (s *IgnoreIdcProbeScanResultRequest) SetIgnoreAction(v int32) *IgnoreIdcProbeScanResultRequest {
	s.IgnoreAction = &v
	return s
}

func (s *IgnoreIdcProbeScanResultRequest) SetResourceDirectoryAccountId(v int64) *IgnoreIdcProbeScanResultRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *IgnoreIdcProbeScanResultRequest) SetScanResultIds(v string) *IgnoreIdcProbeScanResultRequest {
	s.ScanResultIds = &v
	return s
}

func (s *IgnoreIdcProbeScanResultRequest) Validate() error {
	return dara.Validate(s)
}
