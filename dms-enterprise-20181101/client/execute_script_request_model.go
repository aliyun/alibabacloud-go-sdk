// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecuteScriptRequest interface {
  dara.Model
  String() string
  GoString() string
  SetDbId(v int32) *ExecuteScriptRequest
  GetDbId() *int32 
  SetLogic(v bool) *ExecuteScriptRequest
  GetLogic() *bool 
  SetRealLoginUserUid(v string) *ExecuteScriptRequest
  GetRealLoginUserUid() *string 
  SetScript(v string) *ExecuteScriptRequest
  GetScript() *string 
  SetTid(v int64) *ExecuteScriptRequest
  GetTid() *int64 
}

type ExecuteScriptRequest struct {
  // The database ID.
  // 
  // > This parameter corresponds to the DatabaseId parameter in API operations such as [SearchDatabase](https://help.aliyun.com/document_detail/141876.html), [ListDatabases](https://help.aliyun.com/document_detail/141873.html), and [GetDatabase](https://help.aliyun.com/document_detail/141869.html). You can call these API operations to obtain the database ID.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 123
  DbId *int32 `json:"DbId,omitempty" xml:"DbId,omitempty"`
  // Specifies whether the database is a logical database.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // false
  Logic *bool `json:"Logic,omitempty" xml:"Logic,omitempty"`
  // The Alibaba Cloud account UID of the user who actually calls the API operation. <props="china">For more information, see [Specify the API caller](https://help.aliyun.com/document_detail/2835451.html).
  // 
  // example:
  // 
  // 21400447956867****
  RealLoginUserUid *string `json:"RealLoginUserUid,omitempty" xml:"RealLoginUserUid,omitempty"`
  // The SQL script to be executed. The script can include DQL, DDL, and DML statements. Whether DDL and DML statements are allowed depends on the security control configuration of the instance.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // select dt from report_daily
  Script *string `json:"Script,omitempty" xml:"Script,omitempty"`
  // The tenant ID.
  // 
  // > You can obtain the tenant ID by moving the pointer over the profile picture in the upper-right corner of the console. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
  // 
  // example:
  // 
  // 234
  Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s ExecuteScriptRequest) String() string {
  return dara.Prettify(s)
}

func (s ExecuteScriptRequest) GoString() string {
  return s.String()
}

func (s *ExecuteScriptRequest) GetDbId() *int32  {
  return s.DbId
}

func (s *ExecuteScriptRequest) GetLogic() *bool  {
  return s.Logic
}

func (s *ExecuteScriptRequest) GetRealLoginUserUid() *string  {
  return s.RealLoginUserUid
}

func (s *ExecuteScriptRequest) GetScript() *string  {
  return s.Script
}

func (s *ExecuteScriptRequest) GetTid() *int64  {
  return s.Tid
}

func (s *ExecuteScriptRequest) SetDbId(v int32) *ExecuteScriptRequest {
  s.DbId = &v
  return s
}

func (s *ExecuteScriptRequest) SetLogic(v bool) *ExecuteScriptRequest {
  s.Logic = &v
  return s
}

func (s *ExecuteScriptRequest) SetRealLoginUserUid(v string) *ExecuteScriptRequest {
  s.RealLoginUserUid = &v
  return s
}

func (s *ExecuteScriptRequest) SetScript(v string) *ExecuteScriptRequest {
  s.Script = &v
  return s
}

func (s *ExecuteScriptRequest) SetTid(v int64) *ExecuteScriptRequest {
  s.Tid = &v
  return s
}

func (s *ExecuteScriptRequest) Validate() error {
  return dara.Validate(s)
}

