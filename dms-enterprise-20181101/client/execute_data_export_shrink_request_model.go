// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExecuteDataExportShrinkRequest interface {
  dara.Model
  String() string
  GoString() string
  SetActionDetailShrink(v string) *ExecuteDataExportShrinkRequest
  GetActionDetailShrink() *string 
  SetOrderId(v int64) *ExecuteDataExportShrinkRequest
  GetOrderId() *int64 
  SetRealLoginUserUid(v string) *ExecuteDataExportShrinkRequest
  GetRealLoginUserUid() *string 
  SetTid(v int64) *ExecuteDataExportShrinkRequest
  GetTid() *int64 
}

type ExecuteDataExportShrinkRequest struct {
  // The execution parameters:
  // 
  // ```json
  // 
  // {
  // 
  //   "mode" : "FAST",  // The data export mode. Default value: FAST. NORMAL allows interruptions.
  // 
  //   "encoding" : "UTF8",  // The encoding format.
  // 
  //   "startTime" : "2022-12-22 00:00:00",  // The start time of the export.
  // 
  //   "transaction" : false,    // Specifies whether to enable transactions.
  // 
  //   "fileType" : "SQL"    // The export format.
  // 
  // }
  // 
  // ```
  // 
  // > In addition to the values shown in the preceding example, mode, encoding, and fileType also support the following values:
  // 
  // >- mode: NORMAL.
  // 
  // >- encoding: UTF8MB4, GB2312, ISO_8859_1, GBK, LATAIN1, and CP1252.
  // 
  // >- fileType: XLSX, CSV, JSON, and TXT.
  // 
  // example:
  // 
  // {    "fileType": "CSV",    "encoding": ""  }
  ActionDetailShrink *string `json:"ActionDetail,omitempty" xml:"ActionDetail,omitempty"`
  // The ticket ID.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 1234
  OrderId *int64 `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
  // The Alibaba Cloud account UID of the user who actually calls the API. <props="china">For more information, see [Specify the API caller](https://help.aliyun.com/document_detail/2835451.html).
  // 
  // example:
  // 
  // 21400447956867****
  RealLoginUserUid *string `json:"RealLoginUserUid,omitempty" xml:"RealLoginUserUid,omitempty"`
  // The tenant ID.
  // 
  // > To obtain the tenant ID, move the pointer over the profile picture in the upper-right corner of the console. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
  // 
  // example:
  // 
  // -1
  Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s ExecuteDataExportShrinkRequest) String() string {
  return dara.Prettify(s)
}

func (s ExecuteDataExportShrinkRequest) GoString() string {
  return s.String()
}

func (s *ExecuteDataExportShrinkRequest) GetActionDetailShrink() *string  {
  return s.ActionDetailShrink
}

func (s *ExecuteDataExportShrinkRequest) GetOrderId() *int64  {
  return s.OrderId
}

func (s *ExecuteDataExportShrinkRequest) GetRealLoginUserUid() *string  {
  return s.RealLoginUserUid
}

func (s *ExecuteDataExportShrinkRequest) GetTid() *int64  {
  return s.Tid
}

func (s *ExecuteDataExportShrinkRequest) SetActionDetailShrink(v string) *ExecuteDataExportShrinkRequest {
  s.ActionDetailShrink = &v
  return s
}

func (s *ExecuteDataExportShrinkRequest) SetOrderId(v int64) *ExecuteDataExportShrinkRequest {
  s.OrderId = &v
  return s
}

func (s *ExecuteDataExportShrinkRequest) SetRealLoginUserUid(v string) *ExecuteDataExportShrinkRequest {
  s.RealLoginUserUid = &v
  return s
}

func (s *ExecuteDataExportShrinkRequest) SetTid(v int64) *ExecuteDataExportShrinkRequest {
  s.Tid = &v
  return s
}

func (s *ExecuteDataExportShrinkRequest) Validate() error {
  return dara.Validate(s)
}

