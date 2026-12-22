// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExportApplicationConfigsRequest interface {
  dara.Model
  String() string
  GoString() string
  SetApplicationConfigFiles(v []*ApplicationConfigFile) *ExportApplicationConfigsRequest
  GetApplicationConfigFiles() []*ApplicationConfigFile 
  SetClusterId(v string) *ExportApplicationConfigsRequest
  GetClusterId() *string 
  SetConfigScope(v string) *ExportApplicationConfigsRequest
  GetConfigScope() *string 
  SetExportMode(v string) *ExportApplicationConfigsRequest
  GetExportMode() *string 
  SetFileFormat(v string) *ExportApplicationConfigsRequest
  GetFileFormat() *string 
  SetNodeGroupIds(v []*string) *ExportApplicationConfigsRequest
  GetNodeGroupIds() []*string 
  SetNodeIds(v []*string) *ExportApplicationConfigsRequest
  GetNodeIds() []*string 
  SetRegionId(v string) *ExportApplicationConfigsRequest
  GetRegionId() *string 
}

type ExportApplicationConfigsRequest struct {
  // The list of application configurations to export.
  ApplicationConfigFiles []*ApplicationConfigFile `json:"ApplicationConfigFiles,omitempty" xml:"ApplicationConfigFiles,omitempty" type:"Repeated"`
  // The cluster ID.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // c-b933c5aac8fe****
  ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
  // The configuration scope. Valid values: CLUSTER, NODE_GROUP, NODE, and ALL.
  // 
  // example:
  // 
  // CLUSTER
  ConfigScope *string `json:"ConfigScope,omitempty" xml:"ConfigScope,omitempty"`
  // The export mode for service configurations. Valid values:
  // 
  // - MODIFICATION
  // 
  // - ALL
  // 
  // example:
  // 
  // MODIFICATION
  ExportMode *string `json:"ExportMode,omitempty" xml:"ExportMode,omitempty"`
  // The file format for exporting application configurations. Valid values:
  // 
  // - JSON
  // 
  // - XML
  // 
  // example:
  // 
  // XML
  FileFormat *string `json:"FileFormat,omitempty" xml:"FileFormat,omitempty"`
  // The list of node group IDs.
  NodeGroupIds []*string `json:"NodeGroupIds,omitempty" xml:"NodeGroupIds,omitempty" type:"Repeated"`
  // The list of node IDs.
  NodeIds []*string `json:"NodeIds,omitempty" xml:"NodeIds,omitempty" type:"Repeated"`
  // The region ID.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // cn-hangzhou
  RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ExportApplicationConfigsRequest) String() string {
  return dara.Prettify(s)
}

func (s ExportApplicationConfigsRequest) GoString() string {
  return s.String()
}

func (s *ExportApplicationConfigsRequest) GetApplicationConfigFiles() []*ApplicationConfigFile  {
  return s.ApplicationConfigFiles
}

func (s *ExportApplicationConfigsRequest) GetClusterId() *string  {
  return s.ClusterId
}

func (s *ExportApplicationConfigsRequest) GetConfigScope() *string  {
  return s.ConfigScope
}

func (s *ExportApplicationConfigsRequest) GetExportMode() *string  {
  return s.ExportMode
}

func (s *ExportApplicationConfigsRequest) GetFileFormat() *string  {
  return s.FileFormat
}

func (s *ExportApplicationConfigsRequest) GetNodeGroupIds() []*string  {
  return s.NodeGroupIds
}

func (s *ExportApplicationConfigsRequest) GetNodeIds() []*string  {
  return s.NodeIds
}

func (s *ExportApplicationConfigsRequest) GetRegionId() *string  {
  return s.RegionId
}

func (s *ExportApplicationConfigsRequest) SetApplicationConfigFiles(v []*ApplicationConfigFile) *ExportApplicationConfigsRequest {
  s.ApplicationConfigFiles = v
  return s
}

func (s *ExportApplicationConfigsRequest) SetClusterId(v string) *ExportApplicationConfigsRequest {
  s.ClusterId = &v
  return s
}

func (s *ExportApplicationConfigsRequest) SetConfigScope(v string) *ExportApplicationConfigsRequest {
  s.ConfigScope = &v
  return s
}

func (s *ExportApplicationConfigsRequest) SetExportMode(v string) *ExportApplicationConfigsRequest {
  s.ExportMode = &v
  return s
}

func (s *ExportApplicationConfigsRequest) SetFileFormat(v string) *ExportApplicationConfigsRequest {
  s.FileFormat = &v
  return s
}

func (s *ExportApplicationConfigsRequest) SetNodeGroupIds(v []*string) *ExportApplicationConfigsRequest {
  s.NodeGroupIds = v
  return s
}

func (s *ExportApplicationConfigsRequest) SetNodeIds(v []*string) *ExportApplicationConfigsRequest {
  s.NodeIds = v
  return s
}

func (s *ExportApplicationConfigsRequest) SetRegionId(v string) *ExportApplicationConfigsRequest {
  s.RegionId = &v
  return s
}

func (s *ExportApplicationConfigsRequest) Validate() error {
  if s.ApplicationConfigFiles != nil {
    for _, item := range s.ApplicationConfigFiles {
      if item != nil {
        if err := item.Validate(); err != nil {
          return err
        }
      }
    }
  }
  return nil
}

