// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCloneNamespaceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCloneNamespaces(v []*DescribeCloneNamespaceResponseBodyCloneNamespaces) *DescribeCloneNamespaceResponseBody
	GetCloneNamespaces() []*DescribeCloneNamespaceResponseBodyCloneNamespaces
	SetPageIndex(v int32) *DescribeCloneNamespaceResponseBody
	GetPageIndex() *int32
	SetPageSize(v int32) *DescribeCloneNamespaceResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeCloneNamespaceResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeCloneNamespaceResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *DescribeCloneNamespaceResponseBody
	GetTotalCount() *int64
	SetTotalPage(v int32) *DescribeCloneNamespaceResponseBody
	GetTotalPage() *int32
}

type DescribeCloneNamespaceResponseBody struct {
	// The list of project namespace cloning records.
	CloneNamespaces []*DescribeCloneNamespaceResponseBodyCloneNamespaces `json:"CloneNamespaces,omitempty" xml:"CloneNamespaces,omitempty" type:"Repeated"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageIndex *int32 `json:"PageIndex,omitempty" xml:"PageIndex,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-4718-9012-1234567890AB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of records.
	//
	// example:
	//
	// 4
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	// The total number of pages.
	//
	// example:
	//
	// 1
	TotalPage *int32 `json:"TotalPage,omitempty" xml:"TotalPage,omitempty"`
}

func (s DescribeCloneNamespaceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeCloneNamespaceResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeCloneNamespaceResponseBody) GetCloneNamespaces() []*DescribeCloneNamespaceResponseBodyCloneNamespaces {
	return s.CloneNamespaces
}

func (s *DescribeCloneNamespaceResponseBody) GetPageIndex() *int32 {
	return s.PageIndex
}

func (s *DescribeCloneNamespaceResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeCloneNamespaceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeCloneNamespaceResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeCloneNamespaceResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeCloneNamespaceResponseBody) GetTotalPage() *int32 {
	return s.TotalPage
}

func (s *DescribeCloneNamespaceResponseBody) SetCloneNamespaces(v []*DescribeCloneNamespaceResponseBodyCloneNamespaces) *DescribeCloneNamespaceResponseBody {
	s.CloneNamespaces = v
	return s
}

func (s *DescribeCloneNamespaceResponseBody) SetPageIndex(v int32) *DescribeCloneNamespaceResponseBody {
	s.PageIndex = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBody) SetPageSize(v int32) *DescribeCloneNamespaceResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBody) SetRequestId(v string) *DescribeCloneNamespaceResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBody) SetSuccess(v bool) *DescribeCloneNamespaceResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBody) SetTotalCount(v int64) *DescribeCloneNamespaceResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBody) SetTotalPage(v int32) *DescribeCloneNamespaceResponseBody {
	s.TotalPage = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBody) Validate() error {
	if s.CloneNamespaces != nil {
		for _, item := range s.CloneNamespaces {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeCloneNamespaceResponseBodyCloneNamespaces struct {
	// The reason for the cloning failure.
	//
	// example:
	//
	// Unexpected error
	Failure *string `json:"Failure,omitempty" xml:"Failure,omitempty"`
	// The project namespace cloning configuration.
	NamespaceCloneConf *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf `json:"NamespaceCloneConf,omitempty" xml:"NamespaceCloneConf,omitempty" type:"Struct"`
	// The renaming and job status information during the cloning process.
	NamespaceCloneContext *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContext `json:"NamespaceCloneContext,omitempty" xml:"NamespaceCloneContext,omitempty" type:"Struct"`
	// The ID of the project namespace cloning record.
	//
	// example:
	//
	// 5b95dc6a-4090-40c2-924f-32528197ec8b
	NamespaceCloneId *string `json:"NamespaceCloneId,omitempty" xml:"NamespaceCloneId,omitempty"`
	// The cloning progress for each resource kind.
	NamespaceCloneProgress []*DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgress `json:"NamespaceCloneProgress,omitempty" xml:"NamespaceCloneProgress,omitempty" type:"Repeated"`
	// The instance ID of the source workspace.
	//
	// example:
	//
	// f-cn-wwo36qj****
	SourceInstanceId *string `json:"SourceInstanceId,omitempty" xml:"SourceInstanceId,omitempty"`
	// The name of the source workspace.
	//
	// example:
	//
	// flink-source
	SourceInstanceName *string `json:"SourceInstanceName,omitempty" xml:"SourceInstanceName,omitempty"`
	// The name of the source project namespace.
	//
	// example:
	//
	// di-59084344584****
	SourceNamespace *string `json:"SourceNamespace,omitempty" xml:"SourceNamespace,omitempty"`
	// The ID of the source workspace.
	//
	// example:
	//
	// edcef******b4f
	SourceWorkspace *string `json:"SourceWorkspace,omitempty" xml:"SourceWorkspace,omitempty"`
	// The expected state.
	//
	// example:
	//
	// CLONED
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// The current status.
	//
	// example:
	//
	// INIT
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The instance ID of the target workspace.
	//
	// example:
	//
	// f-cn-wwo36qk****
	TargetInstanceId *string `json:"TargetInstanceId,omitempty" xml:"TargetInstanceId,omitempty"`
	// The name of the target workspace.
	//
	// example:
	//
	// flink-target
	TargetInstanceName *string `json:"TargetInstanceName,omitempty" xml:"TargetInstanceName,omitempty"`
	// The name of the target project namespace.
	//
	// example:
	//
	// di-59084344585****
	TargetNamespace *string `json:"TargetNamespace,omitempty" xml:"TargetNamespace,omitempty"`
	// The ID of the target workspace.
	//
	// example:
	//
	// f5c23******a9e
	TargetWorkspace *string `json:"TargetWorkspace,omitempty" xml:"TargetWorkspace,omitempty"`
}

func (s DescribeCloneNamespaceResponseBodyCloneNamespaces) String() string {
	return dara.Prettify(s)
}

func (s DescribeCloneNamespaceResponseBodyCloneNamespaces) GoString() string {
	return s.String()
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) GetFailure() *string {
	return s.Failure
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) GetNamespaceCloneConf() *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf {
	return s.NamespaceCloneConf
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) GetNamespaceCloneContext() *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContext {
	return s.NamespaceCloneContext
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) GetNamespaceCloneId() *string {
	return s.NamespaceCloneId
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) GetNamespaceCloneProgress() []*DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgress {
	return s.NamespaceCloneProgress
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) GetSourceInstanceId() *string {
	return s.SourceInstanceId
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) GetSourceInstanceName() *string {
	return s.SourceInstanceName
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) GetSourceNamespace() *string {
	return s.SourceNamespace
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) GetSourceWorkspace() *string {
	return s.SourceWorkspace
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) GetState() *string {
	return s.State
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) GetStatus() *string {
	return s.Status
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) GetTargetInstanceId() *string {
	return s.TargetInstanceId
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) GetTargetInstanceName() *string {
	return s.TargetInstanceName
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) GetTargetNamespace() *string {
	return s.TargetNamespace
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) GetTargetWorkspace() *string {
	return s.TargetWorkspace
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) SetFailure(v string) *DescribeCloneNamespaceResponseBodyCloneNamespaces {
	s.Failure = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) SetNamespaceCloneConf(v *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf) *DescribeCloneNamespaceResponseBodyCloneNamespaces {
	s.NamespaceCloneConf = v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) SetNamespaceCloneContext(v *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContext) *DescribeCloneNamespaceResponseBodyCloneNamespaces {
	s.NamespaceCloneContext = v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) SetNamespaceCloneId(v string) *DescribeCloneNamespaceResponseBodyCloneNamespaces {
	s.NamespaceCloneId = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) SetNamespaceCloneProgress(v []*DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgress) *DescribeCloneNamespaceResponseBodyCloneNamespaces {
	s.NamespaceCloneProgress = v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) SetSourceInstanceId(v string) *DescribeCloneNamespaceResponseBodyCloneNamespaces {
	s.SourceInstanceId = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) SetSourceInstanceName(v string) *DescribeCloneNamespaceResponseBodyCloneNamespaces {
	s.SourceInstanceName = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) SetSourceNamespace(v string) *DescribeCloneNamespaceResponseBodyCloneNamespaces {
	s.SourceNamespace = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) SetSourceWorkspace(v string) *DescribeCloneNamespaceResponseBodyCloneNamespaces {
	s.SourceWorkspace = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) SetState(v string) *DescribeCloneNamespaceResponseBodyCloneNamespaces {
	s.State = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) SetStatus(v string) *DescribeCloneNamespaceResponseBodyCloneNamespaces {
	s.Status = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) SetTargetInstanceId(v string) *DescribeCloneNamespaceResponseBodyCloneNamespaces {
	s.TargetInstanceId = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) SetTargetInstanceName(v string) *DescribeCloneNamespaceResponseBodyCloneNamespaces {
	s.TargetInstanceName = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) SetTargetNamespace(v string) *DescribeCloneNamespaceResponseBodyCloneNamespaces {
	s.TargetNamespace = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) SetTargetWorkspace(v string) *DescribeCloneNamespaceResponseBodyCloneNamespaces {
	s.TargetWorkspace = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespaces) Validate() error {
	if s.NamespaceCloneConf != nil {
		if err := s.NamespaceCloneConf.Validate(); err != nil {
			return err
		}
	}
	if s.NamespaceCloneContext != nil {
		if err := s.NamespaceCloneContext.Validate(); err != nil {
			return err
		}
	}
	if s.NamespaceCloneProgress != nil {
		for _, item := range s.NamespaceCloneProgress {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf struct {
	// Specifies whether to clone streaming jobs with state.
	//
	// example:
	//
	// true
	CloneDeploymentWithState *bool `json:"CloneDeploymentWithState,omitempty" xml:"CloneDeploymentWithState,omitempty"`
	// The cloning type.
	//
	// example:
	//
	// PART
	CloneType *string `json:"CloneType,omitempty" xml:"CloneType,omitempty"`
	// The version identifier in the cloning configuration.
	//
	// example:
	//
	// V2
	CloneVersion *string `json:"CloneVersion,omitempty" xml:"CloneVersion,omitempty"`
	// The error handling policy for cloning failures.
	//
	// example:
	//
	// SKIP
	ErrorHandlingMode *string `json:"ErrorHandlingMode,omitempty" xml:"ErrorHandlingMode,omitempty"`
	// The list of selected resource types to clone.
	SelectedCloneTypes []*string `json:"SelectedCloneTypes,omitempty" xml:"SelectedCloneTypes,omitempty" type:"Repeated"`
	// The storage type.
	//
	// example:
	//
	// OSS
	StorageType *string `json:"StorageType,omitempty" xml:"StorageType,omitempty"`
}

func (s DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf) String() string {
	return dara.Prettify(s)
}

func (s DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf) GoString() string {
	return s.String()
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf) GetCloneDeploymentWithState() *bool {
	return s.CloneDeploymentWithState
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf) GetCloneType() *string {
	return s.CloneType
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf) GetCloneVersion() *string {
	return s.CloneVersion
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf) GetErrorHandlingMode() *string {
	return s.ErrorHandlingMode
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf) GetSelectedCloneTypes() []*string {
	return s.SelectedCloneTypes
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf) GetStorageType() *string {
	return s.StorageType
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf) SetCloneDeploymentWithState(v bool) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf {
	s.CloneDeploymentWithState = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf) SetCloneType(v string) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf {
	s.CloneType = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf) SetCloneVersion(v string) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf {
	s.CloneVersion = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf) SetErrorHandlingMode(v string) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf {
	s.ErrorHandlingMode = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf) SetSelectedCloneTypes(v []*string) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf {
	s.SelectedCloneTypes = v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf) SetStorageType(v string) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf {
	s.StorageType = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneConf) Validate() error {
	return dara.Validate(s)
}

type DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContext struct {
	// The metadata renaming records.
	//
	// example:
	//
	// {"CATALOG":[{"OriginalName":"example-catalog","NewName":"example-catalog-copy"}]}
	RenamedMetaData map[string][]*CloneNamespacesNamespaceCloneContextRenamedMetaDataValue `json:"RenamedMetaData,omitempty" xml:"RenamedMetaData,omitempty"`
	// The job information for stateful and stateless cloning.
	StateCloneContext *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContext `json:"StateCloneContext,omitempty" xml:"StateCloneContext,omitempty" type:"Struct"`
}

func (s DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContext) String() string {
	return dara.Prettify(s)
}

func (s DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContext) GoString() string {
	return s.String()
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContext) GetRenamedMetaData() map[string][]*CloneNamespacesNamespaceCloneContextRenamedMetaDataValue {
	return s.RenamedMetaData
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContext) GetStateCloneContext() *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContext {
	return s.StateCloneContext
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContext) SetRenamedMetaData(v map[string][]*CloneNamespacesNamespaceCloneContextRenamedMetaDataValue) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContext {
	s.RenamedMetaData = v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContext) SetStateCloneContext(v *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContext) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContext {
	s.StateCloneContext = v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContext) Validate() error {
	if s.StateCloneContext != nil {
		if err := s.StateCloneContext.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContext struct {
	// The list of jobs cloned with state.
	DeploymentsWithState []*DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithState `json:"DeploymentsWithState,omitempty" xml:"DeploymentsWithState,omitempty" type:"Repeated"`
	// The list of jobs cloned without state.
	DeploymentsWithoutState []*DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithoutState `json:"DeploymentsWithoutState,omitempty" xml:"DeploymentsWithoutState,omitempty" type:"Repeated"`
}

func (s DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContext) String() string {
	return dara.Prettify(s)
}

func (s DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContext) GoString() string {
	return s.String()
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContext) GetDeploymentsWithState() []*DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithState {
	return s.DeploymentsWithState
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContext) GetDeploymentsWithoutState() []*DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithoutState {
	return s.DeploymentsWithoutState
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContext) SetDeploymentsWithState(v []*DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithState) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContext {
	s.DeploymentsWithState = v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContext) SetDeploymentsWithoutState(v []*DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithoutState) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContext {
	s.DeploymentsWithoutState = v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContext) Validate() error {
	if s.DeploymentsWithState != nil {
		for _, item := range s.DeploymentsWithState {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.DeploymentsWithoutState != nil {
		for _, item := range s.DeploymentsWithoutState {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithState struct {
	// The ID of the job in the target project namespace.
	//
	// example:
	//
	// 58718c99-3b29-4c5e-93bb-c9fc4ec7****
	TargetId *string `json:"TargetId,omitempty" xml:"TargetId,omitempty"`
	// The name of the job in the target project namespace.
	//
	// example:
	//
	// flink-stateful-job
	TargetName *string `json:"TargetName,omitempty" xml:"TargetName,omitempty"`
}

func (s DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithState) String() string {
	return dara.Prettify(s)
}

func (s DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithState) GoString() string {
	return s.String()
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithState) GetTargetId() *string {
	return s.TargetId
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithState) GetTargetName() *string {
	return s.TargetName
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithState) SetTargetId(v string) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithState {
	s.TargetId = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithState) SetTargetName(v string) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithState {
	s.TargetName = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithState) Validate() error {
	return dara.Validate(s)
}

type DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithoutState struct {
	// The ID of the job in the target project namespace.
	//
	// example:
	//
	// 58718c99-3b29-4c5e-93bb-c9fc4ec6****
	TargetId *string `json:"TargetId,omitempty" xml:"TargetId,omitempty"`
	// The name of the job in the target project namespace.
	//
	// example:
	//
	// flink-stateless-job
	TargetName *string `json:"TargetName,omitempty" xml:"TargetName,omitempty"`
}

func (s DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithoutState) String() string {
	return dara.Prettify(s)
}

func (s DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithoutState) GoString() string {
	return s.String()
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithoutState) GetTargetId() *string {
	return s.TargetId
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithoutState) GetTargetName() *string {
	return s.TargetName
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithoutState) SetTargetId(v string) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithoutState {
	s.TargetId = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithoutState) SetTargetName(v string) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithoutState {
	s.TargetName = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneContextStateCloneContextDeploymentsWithoutState) Validate() error {
	return dara.Validate(s)
}

type DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgress struct {
	// The cloning statistics for the resource kind.
	CloneProgress *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress `json:"CloneProgress,omitempty" xml:"CloneProgress,omitempty" type:"Struct"`
	// The resource kind.
	//
	// example:
	//
	// CATALOG
	ResourceKind *string `json:"ResourceKind,omitempty" xml:"ResourceKind,omitempty"`
}

func (s DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgress) String() string {
	return dara.Prettify(s)
}

func (s DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgress) GoString() string {
	return s.String()
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgress) GetCloneProgress() *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress {
	return s.CloneProgress
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgress) GetResourceKind() *string {
	return s.ResourceKind
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgress) SetCloneProgress(v *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgress {
	s.CloneProgress = v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgress) SetResourceKind(v string) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgress {
	s.ResourceKind = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgress) Validate() error {
	if s.CloneProgress != nil {
		if err := s.CloneProgress.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress struct {
	// The resource count of resources that failed to clone.
	//
	// example:
	//
	// 1
	Failed *int32 `json:"Failed,omitempty" xml:"Failed,omitempty"`
	// The details of cloning failures.
	//
	// example:
	//
	// {"catalog-1":"Unexpected error"}
	Failures map[string]*string `json:"Failures,omitempty" xml:"Failures,omitempty"`
	// The resource count of successfully cloned resources.
	//
	// example:
	//
	// 3
	Success *int32 `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of resources for the resource kind.
	//
	// example:
	//
	// 4
	Total *int32 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress) String() string {
	return dara.Prettify(s)
}

func (s DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress) GoString() string {
	return s.String()
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress) GetFailed() *int32 {
	return s.Failed
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress) GetFailures() map[string]*string {
	return s.Failures
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress) GetSuccess() *int32 {
	return s.Success
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress) GetTotal() *int32 {
	return s.Total
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress) SetFailed(v int32) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress {
	s.Failed = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress) SetFailures(v map[string]*string) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress {
	s.Failures = v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress) SetSuccess(v int32) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress {
	s.Success = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress) SetTotal(v int32) *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress {
	s.Total = &v
	return s
}

func (s *DescribeCloneNamespaceResponseBodyCloneNamespacesNamespaceCloneProgressCloneProgress) Validate() error {
	return dara.Validate(s)
}
