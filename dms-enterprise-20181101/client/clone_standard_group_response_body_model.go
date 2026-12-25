// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCloneStandardGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *CloneStandardGroupResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *CloneStandardGroupResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *CloneStandardGroupResponseBody
	GetRequestId() *string
	SetStandardGroup(v *CloneStandardGroupResponseBodyStandardGroup) *CloneStandardGroupResponseBody
	GetStandardGroup() *CloneStandardGroupResponseBodyStandardGroup
	SetSuccess(v bool) *CloneStandardGroupResponseBody
	GetSuccess() *bool
}

type CloneStandardGroupResponseBody struct {
	// The error code.
	//
	// example:
	//
	// 403
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// UnknownError
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 34E01EDD-6A16-4CF0-9541-C644D1BE01AA
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The newly cloned rule set.
	StandardGroup *CloneStandardGroupResponseBodyStandardGroup `json:"StandardGroup,omitempty" xml:"StandardGroup,omitempty" type:"Struct"`
	// Indicates whether the request is successful. Valid values:
	//
	// - **true**: The request is successful.
	//
	// - **false**: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CloneStandardGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CloneStandardGroupResponseBody) GoString() string {
	return s.String()
}

func (s *CloneStandardGroupResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *CloneStandardGroupResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *CloneStandardGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CloneStandardGroupResponseBody) GetStandardGroup() *CloneStandardGroupResponseBodyStandardGroup {
	return s.StandardGroup
}

func (s *CloneStandardGroupResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CloneStandardGroupResponseBody) SetErrorCode(v string) *CloneStandardGroupResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *CloneStandardGroupResponseBody) SetErrorMessage(v string) *CloneStandardGroupResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *CloneStandardGroupResponseBody) SetRequestId(v string) *CloneStandardGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *CloneStandardGroupResponseBody) SetStandardGroup(v *CloneStandardGroupResponseBodyStandardGroup) *CloneStandardGroupResponseBody {
	s.StandardGroup = v
	return s
}

func (s *CloneStandardGroupResponseBody) SetSuccess(v bool) *CloneStandardGroupResponseBody {
	s.Success = &v
	return s
}

func (s *CloneStandardGroupResponseBody) Validate() error {
	if s.StandardGroup != nil {
		if err := s.StandardGroup.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CloneStandardGroupResponseBodyStandardGroup struct {
	// The DPI engine type of the instance. For more information about the valid values, see [DbType metric description](https://www.alibabacloud.com/help/en/dms/developer-reference/dbtype-parameter).
	//
	// example:
	//
	// mysql
	DbType *string `json:"DbType,omitempty" xml:"DbType,omitempty"`
	// The description of the rule set.
	//
	// example:
	//
	// Group for instances in finance production environment
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the security rule set.
	//
	// example:
	//
	// 41****
	GroupId *int64 `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The control mode. Valid values:
	//
	// - **NONE_CONTROL**: Flexible management.
	//
	// - **STABLE**: Stable change.
	//
	// - **COMMON**: Security collaboration.
	//
	// example:
	//
	// COMMON
	GroupMode *string `json:"GroupMode,omitempty" xml:"GroupMode,omitempty"`
	// The name of the rule set.
	//
	// example:
	//
	// finance-production
	GroupName *string `json:"GroupName,omitempty" xml:"GroupName,omitempty"`
	// The user ID of the last modifier.
	//
	// example:
	//
	// 51****
	LastModifierId *int64 `json:"LastModifierId,omitempty" xml:"LastModifierId,omitempty"`
}

func (s CloneStandardGroupResponseBodyStandardGroup) String() string {
	return dara.Prettify(s)
}

func (s CloneStandardGroupResponseBodyStandardGroup) GoString() string {
	return s.String()
}

func (s *CloneStandardGroupResponseBodyStandardGroup) GetDbType() *string {
	return s.DbType
}

func (s *CloneStandardGroupResponseBodyStandardGroup) GetDescription() *string {
	return s.Description
}

func (s *CloneStandardGroupResponseBodyStandardGroup) GetGroupId() *int64 {
	return s.GroupId
}

func (s *CloneStandardGroupResponseBodyStandardGroup) GetGroupMode() *string {
	return s.GroupMode
}

func (s *CloneStandardGroupResponseBodyStandardGroup) GetGroupName() *string {
	return s.GroupName
}

func (s *CloneStandardGroupResponseBodyStandardGroup) GetLastModifierId() *int64 {
	return s.LastModifierId
}

func (s *CloneStandardGroupResponseBodyStandardGroup) SetDbType(v string) *CloneStandardGroupResponseBodyStandardGroup {
	s.DbType = &v
	return s
}

func (s *CloneStandardGroupResponseBodyStandardGroup) SetDescription(v string) *CloneStandardGroupResponseBodyStandardGroup {
	s.Description = &v
	return s
}

func (s *CloneStandardGroupResponseBodyStandardGroup) SetGroupId(v int64) *CloneStandardGroupResponseBodyStandardGroup {
	s.GroupId = &v
	return s
}

func (s *CloneStandardGroupResponseBodyStandardGroup) SetGroupMode(v string) *CloneStandardGroupResponseBodyStandardGroup {
	s.GroupMode = &v
	return s
}

func (s *CloneStandardGroupResponseBodyStandardGroup) SetGroupName(v string) *CloneStandardGroupResponseBodyStandardGroup {
	s.GroupName = &v
	return s
}

func (s *CloneStandardGroupResponseBodyStandardGroup) SetLastModifierId(v int64) *CloneStandardGroupResponseBodyStandardGroup {
	s.LastModifierId = &v
	return s
}

func (s *CloneStandardGroupResponseBodyStandardGroup) Validate() error {
	return dara.Validate(s)
}
