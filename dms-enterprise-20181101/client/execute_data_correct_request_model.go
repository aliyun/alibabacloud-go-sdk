// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecuteDataCorrectRequest interface {
  dara.Model
  String() string
  GoString() string
  SetActionDetail(v map[string]interface{}) *ExecuteDataCorrectRequest
  GetActionDetail() map[string]interface{} 
  SetOrderId(v int64) *ExecuteDataCorrectRequest
  GetOrderId() *int64 
  SetRealLoginUserUid(v string) *ExecuteDataCorrectRequest
  GetRealLoginUserUid() *string 
  SetTid(v string) *ExecuteDataCorrectRequest
  GetTid() *string 
}

type ExecuteDataCorrectRequest struct {
  // Parameters for executing the data change:
  // 
  // ```
  // 
  // json
  // 
  // "actionDetail" : {
  // 
  //     "grayType": "FIRST", // Grayscale type. Valid values: "NONE", "FIRST", and "EACH". NONE means no grayscale. FIRST means pause after the first SQL statement runs successfully. EACH means pause after each SQL statement runs successfully.
  // 
  //     "startTime" :"2021-07-01 00:00:00", // Start time for scheduled execution. Omit this parameter if you run immediately.
  // 
  //     "endTime" : "2021-07-01 01:00:00", // End time for scheduled execution. Omit this parameter if you run immediately.
  // 
  //     "transaction" : false,  // Run in transaction mode.
  // 
  //     "backupData" : true, // Back up data.
  // 
  //     "readOnlyCheckEnable": true // Enable primary/secondary check. Set to true to enable or false to disable.
  // 
  //   }
  // 
  // ```
  // 
  // example:
  // 
  // { "grayType": "FIRST","startTime" : "2021-07-01 00:00:00", "endTime" : "2021-07-01 01:00:00", "transaction" : false, "backupData" : true,
  // 
  // "readOnlyCheckEnable": true }
  ActionDetail map[string]interface{} `json:"ActionDetail,omitempty" xml:"ActionDetail,omitempty"`
  // Ticket ID. Call [ListOrders](https://help.aliyun.com/document_detail/144643.html) to get this value.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 406****
  OrderId *int64 `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
  // Alibaba Cloud account UID of the user who calls the API.
  // 
  // example:
  // 
  // 21400447956867****
  RealLoginUserUid *string `json:"RealLoginUserUid,omitempty" xml:"RealLoginUserUid,omitempty"`
  // Tenant ID. Call [GetUserActiveTenant](https://help.aliyun.com/document_detail/198073.html) to get this value.
  // 
  // example:
  // 
  // 3***
  Tid *string `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s ExecuteDataCorrectRequest) String() string {
  return dara.Prettify(s)
}

func (s ExecuteDataCorrectRequest) GoString() string {
  return s.String()
}

func (s *ExecuteDataCorrectRequest) GetActionDetail() map[string]interface{}  {
  return s.ActionDetail
}

func (s *ExecuteDataCorrectRequest) GetOrderId() *int64  {
  return s.OrderId
}

func (s *ExecuteDataCorrectRequest) GetRealLoginUserUid() *string  {
  return s.RealLoginUserUid
}

func (s *ExecuteDataCorrectRequest) GetTid() *string  {
  return s.Tid
}

func (s *ExecuteDataCorrectRequest) SetActionDetail(v map[string]interface{}) *ExecuteDataCorrectRequest {
  s.ActionDetail = v
  return s
}

func (s *ExecuteDataCorrectRequest) SetOrderId(v int64) *ExecuteDataCorrectRequest {
  s.OrderId = &v
  return s
}

func (s *ExecuteDataCorrectRequest) SetRealLoginUserUid(v string) *ExecuteDataCorrectRequest {
  s.RealLoginUserUid = &v
  return s
}

func (s *ExecuteDataCorrectRequest) SetTid(v string) *ExecuteDataCorrectRequest {
  s.Tid = &v
  return s
}

func (s *ExecuteDataCorrectRequest) Validate() error {
  return dara.Validate(s)
}

