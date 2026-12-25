// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEditTableAssetInfoRequest interface {
  dara.Model
  String() string
  GoString() string
  SetAssetDescription(v string) *EditTableAssetInfoRequest
  GetAssetDescription() *string 
  SetDbId(v string) *EditTableAssetInfoRequest
  GetDbId() *string 
  SetSummary(v string) *EditTableAssetInfoRequest
  GetSummary() *string 
  SetTableName(v string) *EditTableAssetInfoRequest
  GetTableName() *string 
  SetTid(v int64) *EditTableAssetInfoRequest
  GetTid() *int64 
  SetTitle(v string) *EditTableAssetInfoRequest
  GetTitle() *string 
}

type EditTableAssetInfoRequest struct {
  // The business description of the table (AI-enhanced description), which is used for semantic table search. If you leave this parameter empty, the original description is cleared.
  // 
  // example:
  // 
  // Stores basic user order information, including order status, amount, and shipping address
  AssetDescription *string `json:"AssetDescription,omitempty" xml:"AssetDescription,omitempty"`
  // The database ID. You can call the [ListDatabases](https://help.aliyun.com/document_detail/141873.html) operation to obtain the ID.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 1***
  DbId *string `json:"DbId,omitempty" xml:"DbId,omitempty"`
  // The business summary of the table, which is used for semantic table search. If you leave this parameter empty, the original summary is cleared.
  // 
  // example:
  // 
  // Primary order table
  Summary *string `json:"Summary,omitempty" xml:"Summary,omitempty"`
  // The table name.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // order_info
  TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
  // The tenant ID.
  // 
  // > Move the pointer over the profile picture in the upper-right corner of the console to view the tenant ID. For more information, see [View tenant information](https://help.aliyun.com/document_detail/181330.html).
  // 
  // example:
  // 
  // 3***
  Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
  // The Chinese name of the table. If you leave this parameter empty, the original value remains unchanged.
  // 
  // example:
  // 
  // Order information table
  Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s EditTableAssetInfoRequest) String() string {
  return dara.Prettify(s)
}

func (s EditTableAssetInfoRequest) GoString() string {
  return s.String()
}

func (s *EditTableAssetInfoRequest) GetAssetDescription() *string  {
  return s.AssetDescription
}

func (s *EditTableAssetInfoRequest) GetDbId() *string  {
  return s.DbId
}

func (s *EditTableAssetInfoRequest) GetSummary() *string  {
  return s.Summary
}

func (s *EditTableAssetInfoRequest) GetTableName() *string  {
  return s.TableName
}

func (s *EditTableAssetInfoRequest) GetTid() *int64  {
  return s.Tid
}

func (s *EditTableAssetInfoRequest) GetTitle() *string  {
  return s.Title
}

func (s *EditTableAssetInfoRequest) SetAssetDescription(v string) *EditTableAssetInfoRequest {
  s.AssetDescription = &v
  return s
}

func (s *EditTableAssetInfoRequest) SetDbId(v string) *EditTableAssetInfoRequest {
  s.DbId = &v
  return s
}

func (s *EditTableAssetInfoRequest) SetSummary(v string) *EditTableAssetInfoRequest {
  s.Summary = &v
  return s
}

func (s *EditTableAssetInfoRequest) SetTableName(v string) *EditTableAssetInfoRequest {
  s.TableName = &v
  return s
}

func (s *EditTableAssetInfoRequest) SetTid(v int64) *EditTableAssetInfoRequest {
  s.Tid = &v
  return s
}

func (s *EditTableAssetInfoRequest) SetTitle(v string) *EditTableAssetInfoRequest {
  s.Title = &v
  return s
}

func (s *EditTableAssetInfoRequest) Validate() error {
  return dara.Validate(s)
}

