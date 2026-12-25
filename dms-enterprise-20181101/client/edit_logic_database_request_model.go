// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEditLogicDatabaseRequest interface {
  dara.Model
  String() string
  GoString() string
  SetAlias(v string) *EditLogicDatabaseRequest
  GetAlias() *string 
  SetDatabaseIds(v []*int64) *EditLogicDatabaseRequest
  GetDatabaseIds() []*int64 
  SetLogicDbId(v int64) *EditLogicDatabaseRequest
  GetLogicDbId() *int64 
  SetTid(v int64) *EditLogicDatabaseRequest
  GetTid() *int64 
}

type EditLogicDatabaseRequest struct {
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
  DatabaseIds []*int64 `json:"DatabaseIds,omitempty" xml:"DatabaseIds,omitempty" type:"Repeated"`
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

func (s EditLogicDatabaseRequest) String() string {
  return dara.Prettify(s)
}

func (s EditLogicDatabaseRequest) GoString() string {
  return s.String()
}

func (s *EditLogicDatabaseRequest) GetAlias() *string  {
  return s.Alias
}

func (s *EditLogicDatabaseRequest) GetDatabaseIds() []*int64  {
  return s.DatabaseIds
}

func (s *EditLogicDatabaseRequest) GetLogicDbId() *int64  {
  return s.LogicDbId
}

func (s *EditLogicDatabaseRequest) GetTid() *int64  {
  return s.Tid
}

func (s *EditLogicDatabaseRequest) SetAlias(v string) *EditLogicDatabaseRequest {
  s.Alias = &v
  return s
}

func (s *EditLogicDatabaseRequest) SetDatabaseIds(v []*int64) *EditLogicDatabaseRequest {
  s.DatabaseIds = v
  return s
}

func (s *EditLogicDatabaseRequest) SetLogicDbId(v int64) *EditLogicDatabaseRequest {
  s.LogicDbId = &v
  return s
}

func (s *EditLogicDatabaseRequest) SetTid(v int64) *EditLogicDatabaseRequest {
  s.Tid = &v
  return s
}

func (s *EditLogicDatabaseRequest) Validate() error {
  return dara.Validate(s)
}

