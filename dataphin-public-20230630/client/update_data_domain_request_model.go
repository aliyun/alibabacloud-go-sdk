// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDataDomainRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOpTenantId(v int64) *UpdateDataDomainRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *UpdateDataDomainRequest
	GetOpUserId() *string
	SetUpdateCommand(v *UpdateDataDomainRequestUpdateCommand) *UpdateDataDomainRequest
	GetUpdateCommand() *UpdateDataDomainRequestUpdateCommand
}

type UpdateDataDomainRequest struct {
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// The update request.
	//
	// This parameter is required.
	UpdateCommand *UpdateDataDomainRequestUpdateCommand `json:"UpdateCommand,omitempty" xml:"UpdateCommand,omitempty" type:"Struct"`
}

func (s UpdateDataDomainRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataDomainRequest) GoString() string {
	return s.String()
}

func (s *UpdateDataDomainRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *UpdateDataDomainRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *UpdateDataDomainRequest) GetUpdateCommand() *UpdateDataDomainRequestUpdateCommand {
	return s.UpdateCommand
}

func (s *UpdateDataDomainRequest) SetOpTenantId(v int64) *UpdateDataDomainRequest {
	s.OpTenantId = &v
	return s
}

func (s *UpdateDataDomainRequest) SetOpUserId(v string) *UpdateDataDomainRequest {
	s.OpUserId = &v
	return s
}

func (s *UpdateDataDomainRequest) SetUpdateCommand(v *UpdateDataDomainRequestUpdateCommand) *UpdateDataDomainRequest {
	s.UpdateCommand = v
	return s
}

func (s *UpdateDataDomainRequest) Validate() error {
	if s.UpdateCommand != nil {
		if err := s.UpdateCommand.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateDataDomainRequestUpdateCommand struct {
	// The abbreviation of the data domain.
	//
	// This parameter is required.
	//
	// example:
	//
	// dm_code_name
	Abbreviation *string `json:"Abbreviation,omitempty" xml:"Abbreviation,omitempty"`
	// The business unit ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 545844456
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// Specifies whether to clear the parent relationship. If you omit this parameter or set it to false, the parent relationship is not cleared. If you set it to true, the data domain is moved to the root level. In this case, you must omit ParentId. Otherwise, the request fails.
	//
	// example:
	//
	// true
	ClearParent *bool `json:"ClearParent,omitempty" xml:"ClearParent,omitempty"`
	// The data domain ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1241844456
	DataDomainId *int64 `json:"DataDomainId,omitempty" xml:"DataDomainId,omitempty"`
	// The description of the data domain.
	//
	// example:
	//
	// test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The display name of the data domain.
	//
	// This parameter is required.
	//
	// example:
	//
	// Data domain test
	DisplayName *string `json:"DisplayName,omitempty" xml:"DisplayName,omitempty"`
	// The data domain code.
	//
	// This parameter is required.
	//
	// example:
	//
	// dm_code_name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the parent data domain.
	//
	// example:
	//
	// 10232311
	ParentId *int64 `json:"ParentId,omitempty" xml:"ParentId,omitempty"`
}

func (s UpdateDataDomainRequestUpdateCommand) String() string {
	return dara.Prettify(s)
}

func (s UpdateDataDomainRequestUpdateCommand) GoString() string {
	return s.String()
}

func (s *UpdateDataDomainRequestUpdateCommand) GetAbbreviation() *string {
	return s.Abbreviation
}

func (s *UpdateDataDomainRequestUpdateCommand) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *UpdateDataDomainRequestUpdateCommand) GetClearParent() *bool {
	return s.ClearParent
}

func (s *UpdateDataDomainRequestUpdateCommand) GetDataDomainId() *int64 {
	return s.DataDomainId
}

func (s *UpdateDataDomainRequestUpdateCommand) GetDescription() *string {
	return s.Description
}

func (s *UpdateDataDomainRequestUpdateCommand) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateDataDomainRequestUpdateCommand) GetName() *string {
	return s.Name
}

func (s *UpdateDataDomainRequestUpdateCommand) GetParentId() *int64 {
	return s.ParentId
}

func (s *UpdateDataDomainRequestUpdateCommand) SetAbbreviation(v string) *UpdateDataDomainRequestUpdateCommand {
	s.Abbreviation = &v
	return s
}

func (s *UpdateDataDomainRequestUpdateCommand) SetBizUnitId(v int64) *UpdateDataDomainRequestUpdateCommand {
	s.BizUnitId = &v
	return s
}

func (s *UpdateDataDomainRequestUpdateCommand) SetClearParent(v bool) *UpdateDataDomainRequestUpdateCommand {
	s.ClearParent = &v
	return s
}

func (s *UpdateDataDomainRequestUpdateCommand) SetDataDomainId(v int64) *UpdateDataDomainRequestUpdateCommand {
	s.DataDomainId = &v
	return s
}

func (s *UpdateDataDomainRequestUpdateCommand) SetDescription(v string) *UpdateDataDomainRequestUpdateCommand {
	s.Description = &v
	return s
}

func (s *UpdateDataDomainRequestUpdateCommand) SetDisplayName(v string) *UpdateDataDomainRequestUpdateCommand {
	s.DisplayName = &v
	return s
}

func (s *UpdateDataDomainRequestUpdateCommand) SetName(v string) *UpdateDataDomainRequestUpdateCommand {
	s.Name = &v
	return s
}

func (s *UpdateDataDomainRequestUpdateCommand) SetParentId(v int64) *UpdateDataDomainRequestUpdateCommand {
	s.ParentId = &v
	return s
}

func (s *UpdateDataDomainRequestUpdateCommand) Validate() error {
	return dara.Validate(s)
}
