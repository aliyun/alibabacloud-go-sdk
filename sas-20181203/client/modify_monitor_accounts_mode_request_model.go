// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyMonitorAccountsModeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountIds(v string) *ModifyMonitorAccountsModeRequest
	GetAccountIds() *string
	SetMode(v int32) *ModifyMonitorAccountsModeRequest
	GetMode() *int32
}

type ModifyMonitorAccountsModeRequest struct {
	// The list of IDs of member accounts (Alibaba Cloud account UIDs) for which to modify the policy pattern. Separate multiple IDs with commas. This parameter is required. If this parameter is empty, IllegalAccountIds is returned. The accounts must be managed. Otherwise, AccountIdNotInResourceDirectory is returned. You can call the ListAccountsInResourceDirectory operation to obtain the IDs of member accounts.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1026780160******,1457515594******
	AccountIds *string `json:"AccountIds,omitempty" xml:"AccountIds,omitempty"`
	// The policy mode. This parameter is required. Valid values:
	//
	// - **0**: CUSTOM (custom mode).
	//
	// - **1**: INHERITED (inherited mode).
	//
	// If you specify other values, IllegalAccountMode is returned. The default value for newly managed accounts is 0 (custom). The mode values are saved in batches by account and returned by query operations.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	Mode *int32 `json:"Mode,omitempty" xml:"Mode,omitempty"`
}

func (s ModifyMonitorAccountsModeRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyMonitorAccountsModeRequest) GoString() string {
	return s.String()
}

func (s *ModifyMonitorAccountsModeRequest) GetAccountIds() *string {
	return s.AccountIds
}

func (s *ModifyMonitorAccountsModeRequest) GetMode() *int32 {
	return s.Mode
}

func (s *ModifyMonitorAccountsModeRequest) SetAccountIds(v string) *ModifyMonitorAccountsModeRequest {
	s.AccountIds = &v
	return s
}

func (s *ModifyMonitorAccountsModeRequest) SetMode(v int32) *ModifyMonitorAccountsModeRequest {
	s.Mode = &v
	return s
}

func (s *ModifyMonitorAccountsModeRequest) Validate() error {
	return dara.Validate(s)
}
