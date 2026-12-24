// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAssetSelectionSelectedTargetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ListAssetSelectionSelectedTargetRequest
	GetResourceDirectoryAccountId() *int64
	SetSelectionKey(v string) *ListAssetSelectionSelectedTargetRequest
	GetSelectionKey() *string
	SetTargetList(v []*string) *ListAssetSelectionSelectedTargetRequest
	GetTargetList() []*string
}

type ListAssetSelectionSelectedTargetRequest struct {
	// The ID of the member account in the resource folder (Alibaba Cloud account).
	//
	// >You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The unique identifier for this asset selection.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2e6ab33d-4e00-4581-ac16-0dd1f9ad****
	SelectionKey *string `json:"SelectionKey,omitempty" xml:"SelectionKey,omitempty"`
	// The query list.
	TargetList []*string `json:"TargetList,omitempty" xml:"TargetList,omitempty" type:"Repeated"`
}

func (s ListAssetSelectionSelectedTargetRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAssetSelectionSelectedTargetRequest) GoString() string {
	return s.String()
}

func (s *ListAssetSelectionSelectedTargetRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListAssetSelectionSelectedTargetRequest) GetSelectionKey() *string {
	return s.SelectionKey
}

func (s *ListAssetSelectionSelectedTargetRequest) GetTargetList() []*string {
	return s.TargetList
}

func (s *ListAssetSelectionSelectedTargetRequest) SetResourceDirectoryAccountId(v int64) *ListAssetSelectionSelectedTargetRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListAssetSelectionSelectedTargetRequest) SetSelectionKey(v string) *ListAssetSelectionSelectedTargetRequest {
	s.SelectionKey = &v
	return s
}

func (s *ListAssetSelectionSelectedTargetRequest) SetTargetList(v []*string) *ListAssetSelectionSelectedTargetRequest {
	s.TargetList = v
	return s
}

func (s *ListAssetSelectionSelectedTargetRequest) Validate() error {
	return dara.Validate(s)
}
