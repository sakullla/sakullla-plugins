package dockerapp

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/nginx-reverse-emby/plugin-sdk/go/rpcplugin"
)

const MaxConfigBytes = 1 << 20

type TypedHandleAdmission interface {
	// Prepare validates/acquires a transaction without any host-visible effect.
	Prepare(context.Context, pluginsdk.RPCHandshakeRequest, []App) (PreparedAdmission, error)
}
type TypedHandleAdmissionFunc func(context.Context, pluginsdk.RPCHandshakeRequest, []App) (PreparedAdmission, error)

func (function TypedHandleAdmissionFunc) Prepare(ctx context.Context, request pluginsdk.RPCHandshakeRequest, apps []App) (PreparedAdmission, error) {
	return function(ctx, request, apps)
}

// PreparedAdmission is controller-owned after Prepare returns. Commit may
// perform effects. Abort must be idempotent and non-blocking; generation revoke
// invokes it synchronously as the final compensation boundary.
type PreparedAdmission interface {
	Commit(context.Context) error
	Abort()
}

type PreparedAdmissionFuncs struct {
	CommitFunc func(context.Context) error
	AbortFunc  func()
}

func (prepared PreparedAdmissionFuncs) Commit(ctx context.Context) error {
	if prepared.CommitFunc == nil {
		return nil
	}
	return prepared.CommitFunc(ctx)
}
func (prepared PreparedAdmissionFuncs) Abort() {
	if prepared.AbortFunc != nil {
		prepared.AbortFunc()
	}
}

type unavailableAdmission struct{}

func (unavailableAdmission) Prepare(context.Context, pluginsdk.RPCHandshakeRequest, []App) (PreparedAdmission, error) {
	return nil, ErrTypedHandlesUnavailable
}

type AppStateStore interface {
	LoadApps(context.Context) ([]App, bool, error)
	StoreApps(context.Context, []App) error
	LoadRuntime(context.Context) (map[string]bool, bool, error)
	StoreRuntime(context.Context, map[string]bool) error
}

type ControllerConfig struct {
	PackageDigest, ArtifactDigest                              string
	Admission                                                  TypedHandleAdmission
	PrepareGate                                                func(context.Context) error
	PrepareTimeout, ActivateTimeout, StopTimeout, DrainTimeout time.Duration
	UIEngineSource                                             AgentEngineSource
	UIApply                                                    AppApplyExecutor
	UIStart                                                    StartExecutor
	UIStop                                                     StopExecutor
	UIRestart                                                  RestartExecutor
	UILogs                                                     ServiceLogReader
	UIFiles                                                    AppFilesHandle
	UIRemove                                                   AppRemoveExecutor
	UIDiskCleanup                                              DiskCleanupHandle
	UIHTTPRule                                                 HTTPRuleCreateHandle
	UIHTTPRuleList                                             HTTPRuleListHandle
	UIHTTPRuleDelete                                           HTTPRuleDeleteHandle
	UIHTTPBackendOffer                                         HTTPBackendOfferReplaceHandle
	UIAuditor                                                  Auditor
	UIWorkDirRoot                                              string
	UIRolloutExecutor                                          RolloutExecutor
	UIImageObserver                                            ImageUpdateObserver
	UIRuntimeObserver                                          AppRuntimeObserver
	CommandRunner                                              CommandRunner
	CallImages                                                 ImageUpdateObserver
	UIAppState                                                 AppStateStore
	UIDeploymentState                                          DeploymentStateStore
	BackupSecrets                                              ScopedSecretSource
	UIBackup                                                   BackupRuntime
	UIDeploy                                                   DeploySupervisor
	UIServiceAction                                            ServiceActionExecutor
	UILogOptions                                               AppLogOptionsReader
	UINodeStats                                                NodeStatsObserver
	UIContainerInspect                                         ContainerInspector
	UINodeResources                                            NodeResourcesHandle
	UINodeResourceInspect                                      NodeResourceInspector
	UIComposeConfigCheck                                       ComposeConfigChecker
	UIUnmanaged                                                UnmanagedContainerHandle
	UIActivityState                                            activitySnapshotStore
	UIAppMetaState                                             appMetaSnapshotStore
	UITemplateState                                            templateSnapshotStore
	UIScheduleState                                            scheduleSnapshotStore
	UIRevisionState                                            revisionSnapshotStore
	UINotificationState                                        notificationSnapshotStore
	UIEventEmitter                                             *HostEventEmitter
	SSRFPublicClient                                           *http.Client
	SSRFLANClient                                              *http.Client
	ReleaseNotesAPIBase                                        string
	AsyncJobConcurrency                                        int
	SchedulerInterval                                          time.Duration
	SchedulerInitialDelay                                      time.Duration
	SchedulerNow                                               func() time.Time
	EngineCacheTTL                                             time.Duration
	RuntimeWarmupInterval                                      time.Duration
	RuntimeWarmupInitialDelay                                  time.Duration
	AgentDockerPSCacheTTL                                      time.Duration
	AgentEngineVersionCacheTTL                                 time.Duration
}

type Controller struct {
	*rpcplugin.Adapter
	mu                        sync.Mutex
	apps                      []App
	registryMirror            string
	resourceGroupRef          string
	admission                 TypedHandleAdmission
	prepareGate               func(context.Context) error
	commit                    *rpcplugin.Handle[*commitEpoch]
	epoch                     *commitEpoch
	uiEngineSource            AgentEngineSource
	uiApply                   AppApplyExecutor
	uiStart                   StartExecutor
	uiStop                    StopExecutor
	uiRestart                 RestartExecutor
	uiLogs                    ServiceLogReader
	uiFiles                   AppFilesHandle
	uiRemove                  AppRemoveExecutor
	uiDiskCleanup             DiskCleanupHandle
	uiHTTPRule                HTTPRuleCreateHandle
	uiHTTPRuleList            HTTPRuleListHandle
	uiHTTPRuleDelete          HTTPRuleDeleteHandle
	uiHTTPBackendOffer        HTTPBackendOfferReplaceHandle
	uiAuditor                 Auditor
	uiWorkDirRoot             string
	uiRollout                 Rollout
	uiImageObserver           ImageUpdateObserver
	uiRuntimeObserver         AppRuntimeObserver
	commandRunner             CommandRunner
	callImages                ImageUpdateObserver
	uiAppState                AppStateStore
	appStateMu                sync.Mutex // serializes persisted apps/runtime read-modify-write transitions; acquire before mu.
	backupSecrets             ScopedSecretSource
	uiBackup                  BackupRuntime
	backupSettings            BackupSettings
	configDocument            []byte
	appRuntime                map[string]bool
	runtimeCache              map[string]cachedAppRuntime
	runtimeCacheEpoch         map[string]uint64
	runtimeInFlight           map[string]*runtimeBatchFlight
	runtimeNow                func() time.Time
	engineCacheTTL            time.Duration
	engineCache               map[string]cachedEngineReport
	engineInFlight            map[string]*engineProbeFlight
	runtimeWarmupInterval     time.Duration
	runtimeWarmupInitialDelay time.Duration
	runtimeWarmupCancel       context.CancelFunc
	agentDockerPSCacheTTL     time.Duration
	agentDockerPSCache        agentCommandCacheEntry
	agentEngineCacheTTL       time.Duration
	agentEngineVersionCache   agentCommandCacheEntry
	lastOffersPublished       bool
	lastOffersDigest          [32]byte
	imageCache                map[string]cachedImageObservation
	imageRefresh              map[string]bool
	imagePending              map[string]bool
	imagePendingOrder         []string
	imageTagInFlight          map[string]*imageTagFlight
	imageObserveToken         map[string]uint64
	imageDeleteEpoch          map[string]uint64
	imageSlots                chan struct{}
	imageUpdateLocks          sync.Map // app ID -> *sync.Mutex; serializes observation commits and manual digest updates.
	mirrorMu                  sync.Mutex
	mirrorCache               []*url.URL
	mirrorCacheAt             time.Time
	mirrorCacheOK             bool
	mirrorCacheErr            error
	mirrorInFlight            *mirrorLookupFlight
	uiDeploy                  DeploySupervisor
	uiServiceAction           ServiceActionExecutor
	uiLogOptions              AppLogOptionsReader
	uiNodeStats               NodeStatsObserver
	uiContainerInspect        ContainerInspector
	uiNodeResources           NodeResourcesHandle
	uiNodeResourceInspect     NodeResourceInspector
	uiComposeConfigCheck      ComposeConfigChecker
	uiUnmanaged               UnmanagedContainerHandle
	activityStore             *persistedActivityStore
	appMetaStore              *persistedAppMetaStore
	templateStore             *persistedTemplateStore
	scheduleStore             *persistedScheduleStore
	revisionStore             *persistedRevisionStore
	notifyStore               *persistedNotificationStore
	notifier                  *notificationDispatcher
	releaseNotes              *releaseNotesFetcher
	ssrfPublicClient          *http.Client
	ssrfLANClient             *http.Client
	eventEmitter              *HostEventEmitter
	asyncJobs                 *asyncJobManager
	schedulerInterval         time.Duration
	schedulerInitialDelay     time.Duration
	schedulerNow              func() time.Time
	schedulerCancel           context.CancelFunc
	schedulerRunning          atomic.Bool
	deployMu                  sync.Mutex
	deployRuns                map[string]*activeDeploy
	pullJobs                  map[string]*composePullJob
	deployStarter             deployProcessStarter
	pendingDeploys            map[string]pendingDeploy
	pendingDeployTasks        map[string]string
	imageUpdateJobs           map[string]*imageUpdateJob
}

func (controller *Controller) lockImageUpdate(appID string) func() {
	value, _ := controller.imageUpdateLocks.LoadOrStore(appID, &sync.Mutex{})
	mutex := value.(*sync.Mutex)
	mutex.Lock()
	return mutex.Unlock
}

type cachedImageObservation struct {
	RecoveryAt        time.Time
	Image             string
	LatestDigest      string
	TagsByImage       map[string][]string
	TagEntriesByImage map[string][]ImageTagEntry
	FailedByImage     map[string]bool
	FailedAtByImage   map[string]time.Time
	DigestsByService  map[ServiceImage]cachedImageDigest
	ObservedAt        time.Time
}

type cachedImageDigest struct {
	Current string
	Latest  string
}

type commitEpoch struct {
	generation string
	live       atomic.Bool
}

func NewController(config ControllerConfig) (*Controller, error) {
	if config.Admission == nil {
		config.Admission = unavailableAdmission{}
	}
	timeouts := (rpcplugin.Timeouts{Prepare: config.PrepareTimeout, Activate: config.ActivateTimeout, Stop: config.StopTimeout, Drain: config.DrainTimeout}).WithDefaults(rpcplugin.UniformTimeouts(time.Second))
	auditor := config.UIAuditor
	if auditor == nil {
		auditor = AuditorFunc(func(AuditRecord) {})
	}
	deployments := config.UIDeploymentState
	if deployments == nil {
		deployments = NewDeploymentStore()
	}
	httpRuleList := config.UIHTTPRuleList
	if httpRuleList == nil {
		if lister, ok := config.UIHTTPRule.(HTTPRuleListHandle); ok {
			httpRuleList = lister
		}
	}
	httpRuleDelete := config.UIHTTPRuleDelete
	if httpRuleDelete == nil {
		if deleter, ok := config.UIHTTPRule.(HTTPRuleDeleteHandle); ok {
			httpRuleDelete = deleter
		}
	}
	serviceAction := config.UIServiceAction
	if serviceAction == nil {
		serviceAction = deriveHandle[ServiceActionExecutor](config.UIStart, config.UIApply, config.UILogs, config.UIEngineSource)
	}
	logOptions := config.UILogOptions
	if logOptions == nil {
		logOptions = deriveHandle[AppLogOptionsReader](config.UILogs, config.UIEngineSource)
	}
	nodeStats := config.UINodeStats
	if nodeStats == nil {
		nodeStats = deriveHandle[NodeStatsObserver](config.UIRuntimeObserver, config.UIEngineSource)
	}
	containerInspect := config.UIContainerInspect
	if containerInspect == nil {
		containerInspect = deriveHandle[ContainerInspector](config.UIRuntimeObserver, config.UIEngineSource)
	}
	nodeResources := config.UINodeResources
	if nodeResources == nil {
		nodeResources = deriveHandle[NodeResourcesHandle](config.UIDiskCleanup, config.UIEngineSource)
	}
	nodeResourceInspect := config.UINodeResourceInspect
	if nodeResourceInspect == nil {
		nodeResourceInspect = deriveHandle[NodeResourceInspector](config.UINodeResources, config.UIDiskCleanup, config.UIEngineSource)
	}
	composeConfigCheck := config.UIComposeConfigCheck
	if composeConfigCheck == nil {
		composeConfigCheck = deriveHandle[ComposeConfigChecker](config.UIApply, config.UIEngineSource)
	}
	unmanagedHandle := config.UIUnmanaged
	if unmanagedHandle == nil {
		unmanagedHandle = deriveHandle[UnmanagedContainerHandle](config.UIRuntimeObserver, config.UIEngineSource)
	}

	activityBackend := config.UIActivityState
	if activityBackend == nil {
		activityBackend = deriveHandle[activitySnapshotStore](config.UIAppState)
	}
	if activityBackend == nil {
		activityBackend = &memoryActivitySnapshotStore{}
	}
	appMetaBackend := config.UIAppMetaState
	if appMetaBackend == nil {
		appMetaBackend = deriveHandle[appMetaSnapshotStore](config.UIAppState)
	}
	if appMetaBackend == nil {
		appMetaBackend = &memoryAppMetaSnapshotStore{}
	}
	templateBackend := config.UITemplateState
	if templateBackend == nil {
		templateBackend = deriveHandle[templateSnapshotStore](config.UIAppState)
	}
	if templateBackend == nil {
		templateBackend = &memoryTemplateSnapshotStore{}
	}
	scheduleBackend := config.UIScheduleState
	if scheduleBackend == nil {
		scheduleBackend = deriveHandle[scheduleSnapshotStore](config.UIAppState)
	}
	if scheduleBackend == nil {
		scheduleBackend = &memoryScheduleSnapshotStore{}
	}
	revisionBackend := config.UIRevisionState
	if revisionBackend == nil {
		revisionBackend = deriveHandle[revisionSnapshotStore](config.UIAppState)
	}
	if revisionBackend == nil {
		revisionBackend = &memoryRevisionSnapshotStore{}
	}
	notifyBackend := config.UINotificationState
	if notifyBackend == nil {
		notifyBackend = deriveHandle[notificationSnapshotStore](config.UIAppState)
	}
	if notifyBackend == nil {
		notifyBackend = &memoryNotificationSnapshotStore{}
	}
	eventEmitter := config.UIEventEmitter
	if eventEmitter == nil {
		if provider := deriveHandle[interface{ NewEventEmitter() *HostEventEmitter }](config.UIAppState, config.UIEngineSource); provider != nil {
			eventEmitter = provider.NewEventEmitter()
		}
	}
	activityStore := newPersistedActivityStore(activityBackend)
	appMetaStore := newPersistedAppMetaStore(appMetaBackend)
	templateStore := newPersistedTemplateStore(templateBackend)
	scheduleStore := newPersistedScheduleStore(scheduleBackend)
	revisionStore := newPersistedRevisionStore(revisionBackend)
	notifyStore := newPersistedNotificationStore(notifyBackend)
	asyncJobs := newAsyncJobManager(activityStore, config.AsyncJobConcurrency, config.SchedulerNow)
	ssrfPublic := config.SSRFPublicClient
	if ssrfPublic == nil {
		ssrfPublic = NewSSRFHTTPClient(SSRFClientOptions{
			Policy:  SSRFPolicyStrictPublic,
			Timeout: 10 * time.Second,
		})
	}
	ssrfLAN := config.SSRFLANClient
	if ssrfLAN == nil {
		ssrfLAN = NewSSRFHTTPClient(SSRFClientOptions{
			Policy:  SSRFPolicyAllowPrivateLAN,
			Timeout: notifyRequestTimeout,
		})
	}
	releaseNotes := newReleaseNotesFetcher(ssrfPublic, config.ReleaseNotesAPIBase, config.SchedulerNow)

	controller := &Controller{
		admission: config.Admission, prepareGate: config.PrepareGate,
		uiEngineSource: config.UIEngineSource, uiApply: config.UIApply, uiStart: config.UIStart, uiStop: config.UIStop,
		uiRestart: config.UIRestart, uiLogs: config.UILogs, uiFiles: config.UIFiles, uiRemove: config.UIRemove, uiDiskCleanup: config.UIDiskCleanup, uiHTTPRule: config.UIHTTPRule,
		uiHTTPRuleList: httpRuleList, uiHTTPRuleDelete: httpRuleDelete, uiHTTPBackendOffer: config.UIHTTPBackendOffer,
		uiAuditor: auditor, uiWorkDirRoot: config.UIWorkDirRoot, uiImageObserver: config.UIImageObserver,
		uiRuntimeObserver: config.UIRuntimeObserver,
		commandRunner:     config.CommandRunner, callImages: config.CallImages, uiAppState: config.UIAppState,
		backupSecrets: config.BackupSecrets, uiBackup: config.UIBackup, uiDeploy: config.UIDeploy,
		uiServiceAction: serviceAction, uiLogOptions: logOptions, uiNodeStats: nodeStats,
		uiContainerInspect: containerInspect, uiNodeResources: nodeResources,
		uiNodeResourceInspect: nodeResourceInspect, uiComposeConfigCheck: composeConfigCheck,
		uiUnmanaged: unmanagedHandle,
		activityStore: activityStore, appMetaStore: appMetaStore, templateStore: templateStore,
		scheduleStore: scheduleStore, revisionStore: revisionStore, notifyStore: notifyStore,
		releaseNotes: releaseNotes, ssrfPublicClient: ssrfPublic, ssrfLANClient: ssrfLAN,
		eventEmitter: eventEmitter, asyncJobs: asyncJobs,
		schedulerInterval:     config.SchedulerInterval,
		schedulerInitialDelay: config.SchedulerInitialDelay,
		schedulerNow:          config.SchedulerNow,
		appRuntime:            map[string]bool{}, runtimeCache: map[string]cachedAppRuntime{}, runtimeCacheEpoch: map[string]uint64{},
		runtimeInFlight:           map[string]*runtimeBatchFlight{},
		engineCacheTTL:            config.EngineCacheTTL,
		engineCache:               map[string]cachedEngineReport{},
		engineInFlight:            map[string]*engineProbeFlight{},
		runtimeWarmupInterval:     config.RuntimeWarmupInterval,
		runtimeWarmupInitialDelay: config.RuntimeWarmupInitialDelay,
		agentDockerPSCacheTTL:     config.AgentDockerPSCacheTTL,
		agentEngineCacheTTL:       config.AgentEngineVersionCacheTTL,
		imageCache:                map[string]cachedImageObservation{}, imageRefresh: map[string]bool{}, imagePending: map[string]bool{},
		imageTagInFlight:  map[string]*imageTagFlight{},
		imageObserveToken: map[string]uint64{}, imageDeleteEpoch: map[string]uint64{},
		imageSlots: make(chan struct{}, 2),
		uiRollout:  Rollout{Store: deployments, Executor: config.UIRolloutExecutor, Auditor: auditor},
	}
	controller.notifier = newNotificationDispatcher(controller, config.SchedulerNow)
	adapter, err := rpcplugin.NewAdapter(rpcplugin.Config{
		PluginID: PluginID, PluginVersion: PluginVersion, PackageDigest: config.PackageDigest, ArtifactDigest: config.ArtifactDigest,
		Capabilities:      requiredGrants(),
		RequiredGrants:    requiredGrants(),
		SupportedFeatures: supportedFeatures(),
		Timeouts:          timeouts,
	}, rpcplugin.HookFuncs{PrepareFunc: controller.prepare, ActivateFunc: controller.activate, StopFunc: controller.stop})
	if err != nil {
		return nil, err
	}
	controller.Adapter = adapter
	return controller, nil
}
func (controller *Controller) Apps() []App {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	return cloneApps(controller.apps)
}

func (controller *Controller) RegistryMirror() string {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	return controller.registryMirror
}

func (controller *Controller) ResourceGroupRef() string {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	return controller.resourceGroupRef
}

func (controller *Controller) observeAgent(ctx context.Context, agentID string) (AgentEngineReport, error) {
	return controller.observeAgentWithOptions(ctx, agentID, false)
}

func (controller *Controller) prepare(ctx context.Context, generation *rpcplugin.Generation, config []byte) error {
	configuration, err := ParseConfiguration(config)
	if err != nil {
		return err
	}
	var restoredRuntime map[string]bool
	if controller.uiAppState != nil {
		persisted, found, loadErr := controller.uiAppState.LoadApps(ctx)
		if loadErr != nil {
			return loadErr
		}
		if found {
			for index := range persisted {
				persisted[index].restoredGeneration = persisted[index].Generation
				persisted[index].Generation = generation.ID()
				if err := persisted[index].bindCompose(); err != nil {
					return err
				}
			}
			configuration.Apps = persisted
			if err := configuration.Validate(); err != nil {
				return err
			}
		}
		persistedRuntime, runtimeFound, runtimeErr := controller.uiAppState.LoadRuntime(ctx)
		if runtimeErr != nil {
			return runtimeErr
		}
		if runtimeFound {
			restoredRuntime = cloneAppRuntime(persistedRuntime)
		}
	}
	for _, app := range configuration.Apps {
		if app.Generation != generation.ID() {
			return errors.New("app generation does not match lifecycle generation")
		}
	}
	if controller.prepareGate != nil {
		if err := controller.prepareGate(ctx); err != nil {
			return err
		}
	}
	epoch := &commitEpoch{generation: generation.ID()}
	epoch.live.Store(true)
	handle, err := rpcplugin.BindHandle(generation, generationHandleScope, epoch, func(epoch *commitEpoch) {
		epoch.live.Store(false)
		var orphanedDeployTasks []string
		controller.mu.Lock()
		if controller.epoch == epoch {
			controller.stopRuntimeWarmupLocked()
			controller.stopSchedulerLocked()
			controller.apps = nil
			controller.registryMirror = ""
			controller.resourceGroupRef = ""
			controller.backupSettings = BackupSettings{}
			controller.configDocument = nil
			controller.commit = nil
			controller.epoch = nil
			orphanedDeployTasks = controller.clearPendingDeploysLocked()
		}
		controller.mu.Unlock()
		controller.cancelOrphanedDeployTasks(orphanedDeployTasks)
		if controller.asyncJobs != nil {
			controller.asyncJobs.ResetLifecycle()
		}
		if controller.notifier != nil {
			controller.notifier.ResetLifecycle()
		}
		if controller.releaseNotes != nil {
			controller.releaseNotes.Reset()
		}
	})
	if err != nil {
		return err
	}
	return handle.Use(ctx, func(ctx context.Context, epoch *commitEpoch) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		controller.mu.Lock()
		defer controller.mu.Unlock()
		if !epoch.live.Load() {
			return rpcplugin.ErrRevoked
		}
		controller.apps = cloneApps(configuration.Apps)
		if restoredRuntime != nil {
			controller.appRuntime = restoredRuntime
		}
		controller.registryMirror = configuration.RegistryMirror
		controller.resourceGroupRef = configuration.ResourceGroupRef
		// Backup destination settings are host-injected with the config
		// overlay; the raw document is retained so a settings save can rewrite
		// only the backup group and hand the overlay back to the host.
		controller.backupSettings = configuration.Backup.Clone()
		controller.configDocument = append([]byte(nil), config...)
		controller.commit = handle
		controller.epoch = epoch
		return nil
	})
}

func (controller *Controller) activate(ctx context.Context, generation *rpcplugin.Generation) error {
	request, _ := controller.Request()
	controller.mu.Lock()
	apps, handle, epoch := cloneApps(controller.apps), controller.commit, controller.epoch
	controller.mu.Unlock()
	if handle == nil || epoch == nil {
		return rpcplugin.ErrRevoked
	}
	return handle.Use(ctx, func(ctx context.Context, value *commitEpoch) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if value != epoch || !value.live.Load() {
			return rpcplugin.ErrRevoked
		}
		prepared, err := controller.admission.Prepare(ctx, request, apps)
		if err != nil {
			return err
		}
		if prepared == nil {
			return ErrTypedHandlesUnavailable
		}
		transaction, err := rpcplugin.BindHandle(generation, generationHandleScope, prepared, func(prepared PreparedAdmission) { prepared.Abort() })
		if err != nil {
			prepared.Abort()
			return err
		}
		if err := transaction.Use(ctx, func(ctx context.Context, prepared PreparedAdmission) error { return prepared.Commit(ctx) }); err != nil {
			return err
		}
		controller.mu.Lock()
		if controller.epoch == epoch && epoch.live.Load() {
			controller.startRuntimeWarmupLocked(epoch)
			controller.startSchedulerLocked(epoch)
		}
		controller.mu.Unlock()
		return nil
	})
}
func (controller *Controller) stop(context.Context, *rpcplugin.Generation) error {
	controller.mu.Lock()
	controller.stopRuntimeWarmupLocked()
	controller.stopSchedulerLocked()
	controller.apps = nil
	controller.registryMirror = ""
	controller.resourceGroupRef = ""
	controller.backupSettings = BackupSettings{}
	controller.configDocument = nil
	controller.runtimeCache = map[string]cachedAppRuntime{}
	controller.runtimeCacheEpoch = map[string]uint64{}
	controller.runtimeInFlight = map[string]*runtimeBatchFlight{}
	controller.engineCache = map[string]cachedEngineReport{}
	controller.engineInFlight = map[string]*engineProbeFlight{}
	controller.lastOffersPublished = false
	controller.lastOffersDigest = [32]byte{}
	controller.imagePending = map[string]bool{}
	controller.imagePendingOrder = nil
	controller.imageTagInFlight = map[string]*imageTagFlight{}
	orphanedDeployTasks := controller.clearPendingDeploysLocked()
	controller.commit = nil
	controller.epoch = nil
	controller.mu.Unlock()
	controller.cancelOrphanedDeployTasks(orphanedDeployTasks)
	controller.invalidateAgentDockerPSCache()
	controller.agentEngineVersionCache.mu.Lock()
	controller.agentEngineVersionCache.hasValue = false
	controller.agentEngineVersionCache.output = nil
	controller.agentEngineVersionCache.cachedAt = time.Time{}
	controller.agentEngineVersionCache.mu.Unlock()
	controller.mirrorMu.Lock()
	controller.mirrorCache = nil
	controller.mirrorCacheAt = time.Time{}
	controller.mirrorCacheOK = false
	controller.mirrorCacheErr = nil
	controller.mirrorInFlight = nil
	controller.mirrorMu.Unlock()
	if controller.asyncJobs != nil {
		controller.asyncJobs.ResetLifecycle()
	}
	if controller.notifier != nil {
		controller.notifier.ResetLifecycle()
	}
	if controller.releaseNotes != nil {
		controller.releaseNotes.Reset()
	}
	controller.ResetAuxCaches()
	return nil
}

func (controller *Controller) clearPendingDeploysLocked() []string {
	var orphaned []string
	for _, taskID := range controller.pendingDeployTasks {
		if taskID != "" {
			orphaned = append(orphaned, taskID)
		}
	}
	controller.pendingDeploys = nil
	controller.pendingDeployTasks = nil
	return orphaned
}

func (controller *Controller) cancelOrphanedDeployTasks(taskIDs []string) {
	if controller == nil || controller.asyncJobs == nil || len(taskIDs) == 0 {
		return
	}
	for _, taskID := range taskIDs {
		controller.asyncJobs.FinishExternal(taskID, ActivityStatusCanceled, "部署任务已取消", "插件生命周期已结束")
	}
}

func deriveHandle[T any](candidates ...any) T {
	var zero T
	for _, candidate := range candidates {
		if candidate == nil {
			continue
		}
		if typed, ok := candidate.(T); ok {
			return typed
		}
	}
	return zero
}

// BackupSettingsSnapshot returns a copy of the host-injected backup repository
// settings of the live generation.
func (controller *Controller) BackupSettingsSnapshot() BackupSettings {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	return controller.backupSettings.Clone()
}

// setBackupSettings updates the live settings snapshot after a settings save
// was committed to the host; the next prepare re-states it authoritatively.
func (controller *Controller) setBackupSettings(settings BackupSettings) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	controller.backupSettings = normalizeBackupSettings(settings)
}

// generationHandleScope binds process-local overlay state to the panel grant.
const generationHandleScope = "ui.dynamic"

func requiredGrants() []string {
	return []string{
		"http.rule", "ui.dynamic", "service.revocable-resource-handle", "storage.read", "storage.write",
		"secret.scoped.read", "secret.scoped.write",
	}
}

func cloneApps(apps []App) []App {
	if apps == nil {
		return nil
	}
	result := make([]App, len(apps))
	for index, app := range apps {
		result[index] = cloneApp(app)
	}
	return result
}

func cloneAppRuntime(values map[string]bool) map[string]bool {
	result := make(map[string]bool, len(values))
	for key, value := range values {
		result[key] = value
	}
	return result
}
