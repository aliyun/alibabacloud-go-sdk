// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFolderRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFolderPath(v string) *CreateFolderRequest
	GetFolderPath() *string
	SetProjectId(v int64) *CreateFolderRequest
	GetProjectId() *int64
	SetProjectIdentifier(v string) *CreateFolderRequest
	GetProjectIdentifier() *string
}

type CreateFolderRequest struct {
	// The full path of the folder to be created, separated by forward slashes (`/`). When you create a subfolder under a category directory in a business flow, you can call the `ListFolders` operation of the same version to query existing directories in the same workspace. Use the returned `Data.Folders[].FolderPath` as the parent directory path, and append a forward slash (`/`) and the new folder name. Example: `Business_process/System_Data/MaxCompute/import_layer`.
	//
	// This parameter is required.
	//
	// example:
	//
	// Business_process/System_Data/MaxCompute/import_layer
	FolderPath *string `json:"FolderPath,omitempty" xml:"FolderPath,omitempty"`
	// The ID of the DataWorks workspace. You can log on to the DataWorks console and go to the Workspace Management page to obtain the workspace ID. You must specify either this parameter or the **ProjectIdentifier*	- parameter to determine the DataWorks workspace for the API call.
	//
	// example:
	//
	// 10000
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The name of the DataWorks workspace. You can log on to the DataWorks console and go to the Workspace Management page to obtain the workspace name. You must specify either this parameter or the **ProjectId*	- parameter to determine the DataWorks workspace for the API call.
	//
	// example:
	//
	// dw_project
	ProjectIdentifier *string `json:"ProjectIdentifier,omitempty" xml:"ProjectIdentifier,omitempty"`
}

func (s CreateFolderRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateFolderRequest) GoString() string {
	return s.String()
}

func (s *CreateFolderRequest) GetFolderPath() *string {
	return s.FolderPath
}

func (s *CreateFolderRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateFolderRequest) GetProjectIdentifier() *string {
	return s.ProjectIdentifier
}

func (s *CreateFolderRequest) SetFolderPath(v string) *CreateFolderRequest {
	s.FolderPath = &v
	return s
}

func (s *CreateFolderRequest) SetProjectId(v int64) *CreateFolderRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateFolderRequest) SetProjectIdentifier(v string) *CreateFolderRequest {
	s.ProjectIdentifier = &v
	return s
}

func (s *CreateFolderRequest) Validate() error {
	return dara.Validate(s)
}
