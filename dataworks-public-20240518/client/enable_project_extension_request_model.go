// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableProjectExtensionRequest interface {
  dara.Model
  String() string
  GoString() string
  SetExtensionCode(v string) *EnableProjectExtensionRequest
  GetExtensionCode() *string 
  SetProjectId(v int64) *EnableProjectExtensionRequest
  GetProjectId() *int64 
}

type EnableProjectExtensionRequest struct {
  // The unique code of the extension. You can obtain the code of a custom extension from PagingInfo.Extensions returned by ListExtensions.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // a12bc3456789426e9f013ab456789def
  ExtensionCode *string `json:"ExtensionCode,omitempty" xml:"ExtensionCode,omitempty"`
  // The ID of the target workspace. The value must be a positive integer. You can view the ID in the workspace list of the DataWorks console.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 123456
  ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s EnableProjectExtensionRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableProjectExtensionRequest) GoString() string {
  return s.String()
}

func (s *EnableProjectExtensionRequest) GetExtensionCode() *string  {
  return s.ExtensionCode
}

func (s *EnableProjectExtensionRequest) GetProjectId() *int64  {
  return s.ProjectId
}

func (s *EnableProjectExtensionRequest) SetExtensionCode(v string) *EnableProjectExtensionRequest {
  s.ExtensionCode = &v
  return s
}

func (s *EnableProjectExtensionRequest) SetProjectId(v int64) *EnableProjectExtensionRequest {
  s.ProjectId = &v
  return s
}

func (s *EnableProjectExtensionRequest) Validate() error {
  return dara.Validate(s)
}

