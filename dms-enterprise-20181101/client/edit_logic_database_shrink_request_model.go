// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEditLogicDatabaseShrinkRequest interface {
  dara.Model
  String() string
  GoString() string
  SetAlias(v string) *EditLogicDatabaseShrinkRequest
  GetAlias() *string 
  SetDatabaseIdsShrink(v string) *EditLogicDatabaseShrinkRequest
  GetDatabaseIdsShrink() *string 
  SetLogicDbId(v int64) *EditLogicDatabaseShrinkRequest
  GetLogicDbId() *int64 
  SetTid(v int64) *EditLogicDatabaseShrinkRequest
  GetTid() *int64 
}

type EditLogicDatabaseShrinkRequest struct {
  // - To update the alias of the logical database, enter a new alias.
  // 
  // - If you do not need to update the alias, you can call the [GetLogicDatabase](https://help.aliyun.com/document_detail/141872.html) or [GetDBTopology](https://help.aliyun.com/document_detail/211425.html) operation to obtain the value of this parameter.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // test_logic_db
  Alias *string `json:"Alias,omitempty" xml:"Alias,omitempty"`
  // The physical databases that correspond to the logical database.
  // 
  // This parameter is required.
  DatabaseIdsShrink *string `json:"DatabaseIds,omitempty" xml:"DatabaseIds,omitempty"`
  // The ID of the logical database. You can call the [ListLogicDatabases](https://help.aliyun.com/document_detail/141874.html) operation to obtain the value of this parameter.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 1***
  LogicDbId *int64 `json:"LogicDbId,omitempty" xml:"LogicDbId,omitempty"`
  // The tenant ID. You can call the [GetUserActiveTenant](https://help.aliyun.com/document_detail/198073.html) or [ListUserTenants](https://help.aliyun.com/document_detail/198074.html) operation to obtain the value of this parameter.
  // 
  // example:
  // 
  // 3***
  Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s EditLogicDatabaseShrinkRequest) String() string {
  return dara.Prettify(s)
}

func (s EditLogicDatabaseShrinkRequest) GoString() string {
  return s.String()
}

func (s *EditLogicDatabaseShrinkRequest) GetAlias() *string  {
  return s.Alias
}

func (s *EditLogicDatabaseShrinkRequest) GetDatabaseIdsShrink() *string  {
  return s.DatabaseIdsShrink
}

func (s *EditLogicDatabaseShrinkRequest) GetLogicDbId() *int64  {
  return s.LogicDbId
}

func (s *EditLogicDatabaseShrinkRequest) GetTid() *int64  {
  return s.Tid
}

func (s *EditLogicDatabaseShrinkRequest) SetAlias(v string) *EditLogicDatabaseShrinkRequest {
  s.Alias = &v
  return s
}

func (s *EditLogicDatabaseShrinkRequest) SetDatabaseIdsShrink(v string) *EditLogicDatabaseShrinkRequest {
  s.DatabaseIdsShrink = &v
  return s
}

func (s *EditLogicDatabaseShrinkRequest) SetLogicDbId(v int64) *EditLogicDatabaseShrinkRequest {
  s.LogicDbId = &v
  return s
}

func (s *EditLogicDatabaseShrinkRequest) SetTid(v int64) *EditLogicDatabaseShrinkRequest {
  s.Tid = &v
  return s
}

func (s *EditLogicDatabaseShrinkRequest) Validate() error {
  return dara.Validate(s)
}

