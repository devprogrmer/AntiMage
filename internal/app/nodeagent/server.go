package nodeagent

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	ni "github.com/antimage/antimage/internal/app/networkintelligence"
	nodev1 "github.com/antimage/antimage/internal/proto/node/v1"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
	gopsnet "github.com/shirou/gopsutil/v4/net"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"
)

type Server struct {
	networkIntelligenceLifecycle      *ni.Lifecycle
	networkIntelligenceTracker        *ni.Tracker
	networkIntelligenceMu             sync.Mutex
	networkOptimizationMu             sync.Mutex
	networkIntelligenceGeneration     uint64
	networkIntelligenceDetector       *ni.ApplicationDetector
	networkIntelligenceInfrastructure networkInfrastructureSampler
	networkIntelligenceHistory        networkHistorySampler
	networkHistorySampling            atomic.Bool
	nodev1.UnimplementedNodeControlServiceServer
	nodev1.UnimplementedNodeRuntimeServiceServer
	nodev1.UnimplementedNodeUsageServiceServer
	nodev1.UnimplementedNodeLogsServiceServer

	cfg                              Config
	xrayAPIPortFallback              int
	mu                               sync.Mutex
	maintenanceMu                    sync.Mutex
	nativeSessionReceiptMu           sync.Mutex
	nativeSessionReceipts            map[nativeSessionReceiptKey]*nativeSessionReceipt
	xrayTransitionMu                 sync.Mutex
	startedAt                        time.Time
	lastConfig                       string
	lastRuntime                      *exec.Cmd
	lastRuntimeExit                  *xrayRuntimeExit
	xrayRuntimeGeneration            string
	xrayStatsClient                  *xrayStatsClient
	localAccountingFailures          map[string]string
	accountingLastCheckpoint         map[string]int64
	nativeAccountingPolicyMu         sync.RWMutex
	localUsageMu                     sync.Mutex
	localUsageLoaded                 bool
	localUsageDeliveries             []localUsageDelivery
	localUsageDeliveryIndex          *localUsageDeliveryIndex
	localQuotaViews                  map[localQuotaOwner]localQuotaView
	localQuotaAggregates             map[localQuotaAggregateKey]uint64
	runtimePolicy                    *runtimePolicySnapshot
	openVPNRuntimes                  map[string]*openVPNProcess
	anyConnectRuntimes               map[string]*anyConnectProcess
	openVPNTProxySpecs               map[string]openVPNTProxySpec
	openVPNNATSpecs                  map[string]openVPNNATSpec
	l2TPRuntimes                     map[string]*l2TPProcess
	l2TPTProxySpecs                  map[string]openVPNTProxySpec
	l2TPNATSpecs                     map[string]openVPNNATSpec
	pptpRuntimes                     map[string]*pptpProcess
	pptpTProxySpecs                  map[string]openVPNTProxySpec
	pptpNATSpecs                     map[string]openVPNNATSpec
	ikev2Runtimes                    map[string]*ikev2Process
	ikev2TProxySpecs                 map[string]ikev2TProxySpec
	ikev2NATSpecs                    map[string]openVPNNATSpec
	openVPNTProxyStartupReconciled   bool
	wireGuardRuntimes                map[string]wireGuardRuntimeState
	amneziaWGRuntimes                map[string]amneziaWGRuntimeState
	wireGuardDynamicSuppressedPeers  map[string]struct{}
	openVPNUsageMu                   sync.Mutex
	openVPNUsageBaseline             map[string]uint64
	openVPNUsagePending              *openVPNUsagePendingBatch
	openVPNUsageLoaded               bool
	openVPNUsageLastAckedBatchID     string
	anyConnectUsageMu                sync.Mutex
	anyConnectUsageBaseline          map[string]uint64
	anyConnectUsagePending           *anyConnectUsagePendingBatch
	anyConnectUsageLoaded            bool
	anyConnectUsageLastAckedBatchID  string
	l2TPUsageMu                      sync.Mutex
	l2TPUsageBaseline                map[string]uint64
	l2TPUsagePending                 *l2TPUsagePendingBatch
	l2TPUsageLoaded                  bool
	l2TPUsageLastAckedBatchID        string
	pptpUsageMu                      sync.Mutex
	pptpUsageBaseline                map[string]uint64
	pptpUsagePending                 *pptpUsagePendingBatch
	pptpUsageLoaded                  bool
	pptpUsageLastAckedBatchID        string
	ikev2UsageMu                     sync.Mutex
	ikev2SpeedRules                  string // guarded by ikev2UsageMu
	ikev2UsageBaseline               map[string]uint64
	ikev2UsagePending                *ikev2UsagePendingBatch
	ikev2UsageLoaded                 bool
	ikev2UsageLastAckedBatchID       string
	wireGuardUsageMu                 sync.Mutex
	wireGuardUsageBaseline           map[string]uint64
	wireGuardUsagePending            *wireGuardUsagePendingBatch
	wireGuardUsageCarry              map[string]wireGuardUsageCarry
	wireGuardUsageGenerations        map[string]wireGuardOfflineGeneration
	wireGuardGenerationsLoaded       bool
	wireGuardJournalSequence         uint64
	wireGuardSnapshotSequence        uint64
	wireGuardJournalOffset           int64
	wireGuardJournalRecords          uint64
	wireGuardSnapshotPresent         bool
	wireGuardUsageAwaitingReflection []wireGuardUsageAwaitingReflectionBatch
	wireGuardUsageLoaded             bool
	wireGuardUsageLastAckedBatchID   string
	amneziaWGUsageMu                 sync.Mutex
	amneziaWGUsageBaseline           map[string]uint64
	amneziaWGUsagePending            *amneziaWGUsagePendingBatch
	amneziaWGUsageLoaded             bool
	amneziaWGUsageLastAckedBatchID   string
	xrayUsageMu                      sync.Mutex
	xrayUsageBaseline                map[string]uint64
	xrayUsagePending                 *xrayUsagePendingBatch
	xrayAccountingCounters           map[string]accountingCounter
	xrayQuotaRevoked                 map[string]xrayQuotaRevocation
	xrayQuotaPolicyIndex             *xrayQuotaPolicyIndex
	xrayNativeScratch                map[string]uint64
	xrayCounterScratch               map[string]accountingCounter
	xrayPendingReflectionScratch     map[xrayPendingReflectionKey]xrayPendingReflectionTotal
	xrayStatKeyCache                 map[string]xrayStatNativeKey
	xrayAccountingGeneration         string
	xrayAccountingJournalSequence    uint64
	xrayAccountingSnapshotSequence   uint64
	xrayAccountingSnapshotPresent    bool
	xrayAccountingJournalOffset      int64
	xrayAccountingJournalRecords     uint64
	xrayUsageLoaded                  bool
	xrayUsageLastAckedBatchID        string
	xrayUsageBaselineAt              time.Time
	xrayOutboundUsageMu              sync.Mutex
	xrayOutboundUsageBaseline        map[string]uint64
	xrayOutboundUsageGeneration      string
	xrayOutboundUsagePending         *xrayOutboundUsagePendingBatch
	xrayOutboundUsageLoaded          bool
	mergedUsageMu                    sync.Mutex
	mergedUsagePending               *mergedUsagePendingBatch
	mergedUsageLoaded                bool
	mergedUsageLastAckedBatchID      string
	combinedUsageMu                  sync.Mutex
	combinedUsagePending             *combinedUsagePendingBatch
	combinedUsageLoaded              bool
	combinedUsageLastAckedBatchID    string
	torProxies                       map[uint32]*exec.Cmd
	appliedRev                       uint64
	logs                             []string
	lastTransferSample               *transferSample
	nativeLiveMu                     sync.Mutex
	nativeLiveRates                  map[nativeTrafficScopeKey]*nativeTrafficScope
	nativeLiveSeries                 int
	nativeHelperMu                   sync.Mutex
	nativeHelperEntries              map[string]nativeHelperEntry
	nativeHelperScratch              []byte
	nativeHelperClock                uint64
	nativeHelperBytes                int
}

type transferSample struct {
	sampledAt time.Time
	sent      uint64
	received  uint64
}

var (
	torCommandContext  = exec.CommandContext
	torLookPath        = exec.LookPath
	torReadyCheck      = waitForTorSOCKSReady
	xrayCommandContext = exec.CommandContext
)

func New(cfg Config) *Server {
	s := &Server{
		cfg:                             cfg,
		xrayAPIPortFallback:             cfg.XrayAPIPort,
		startedAt:                       time.Now(),
		openVPNRuntimes:                 make(map[string]*openVPNProcess),
		anyConnectRuntimes:              make(map[string]*anyConnectProcess),
		openVPNTProxySpecs:              make(map[string]openVPNTProxySpec),
		openVPNNATSpecs:                 make(map[string]openVPNNATSpec),
		l2TPRuntimes:                    make(map[string]*l2TPProcess),
		l2TPTProxySpecs:                 make(map[string]openVPNTProxySpec),
		l2TPNATSpecs:                    make(map[string]openVPNNATSpec),
		pptpRuntimes:                    make(map[string]*pptpProcess),
		pptpTProxySpecs:                 make(map[string]openVPNTProxySpec),
		pptpNATSpecs:                    make(map[string]openVPNNATSpec),
		ikev2Runtimes:                   make(map[string]*ikev2Process),
		ikev2TProxySpecs:                make(map[string]ikev2TProxySpec),
		ikev2NATSpecs:                   make(map[string]openVPNNATSpec),
		wireGuardRuntimes:               make(map[string]wireGuardRuntimeState),
		amneziaWGRuntimes:               make(map[string]amneziaWGRuntimeState),
		wireGuardDynamicSuppressedPeers: make(map[string]struct{}),
		openVPNUsageBaseline:            make(map[string]uint64),
		anyConnectUsageBaseline:         make(map[string]uint64),
		l2TPUsageBaseline:               make(map[string]uint64),
		pptpUsageBaseline:               make(map[string]uint64),
		wireGuardUsageBaseline:          make(map[string]uint64),
		wireGuardUsageCarry:             make(map[string]wireGuardUsageCarry),
		amneziaWGUsageBaseline:          make(map[string]uint64),
		xrayUsageBaseline:               make(map[string]uint64),
		xrayOutboundUsageBaseline:       make(map[string]uint64),
		torProxies:                      make(map[uint32]*exec.Cmd),
		logs:                            []string{"AntiMage-node agent initialized"},
	}
	s.initializeNetworkIntelligence()
	return s
}

func (s *Server) Run(ctx context.Context) error {
	defer s.stopNetworkIntelligence()
	checkpointInterval, err := nodeAccountingCheckpointInterval()
	if err != nil {
		return err
	}
	quotaInterval, err := localQuotaInterval(os.Getenv("ANTIMAGE_NODE_QUOTA_ENFORCEMENT_INTERVAL"))
	if err != nil {
		return err
	}
	cert, err := tls.LoadX509KeyPair(s.cfg.CertFile, s.cfg.KeyFile)
	if err != nil {
		return fmt.Errorf("load node certificate: %w", err)
	}
	controlTLS, err := nodeControlTLS(s.cfg, cert)
	if err != nil {
		return fmt.Errorf("configure node control authentication: %w", err)
	}
	addr := net.JoinHostPort(s.cfg.ListenHost, fmt.Sprintf("%d", s.cfg.ServicePort))
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	defer s.closeXrayStatsClient()

	defer func() {
		s.stopAllOpenVPNRuntimes()
		s.stopAllAnyConnectRuntimes()
		s.stopAllOpenVPNTProxySpecs()
		s.stopAllOpenVPNNATSpecs()
		s.stopAllL2TPRuntimes()
		s.stopAllL2TPTProxySpecs()
		s.stopAllL2TPNATSpecs()
		s.stopAllPPTPRuntimes()
		s.stopAllPPTPTProxySpecs()
		s.stopAllPPTPNATSpecs()
		s.stopAllIKEv2Runtimes()
		s.stopAllIKEv2TProxySpecs()
		s.stopAllIKEv2NATSpecs()
		s.stopAllWireGuardRuntimes()
		s.stopAllAmneziaWGRuntimes()
		s.clearNativeSpeedLimitsLogged()
		_ = s.stopRuntime()
	}()

	grpcServer := grpc.NewServer(grpc.Creds(credentials.NewTLS(controlTLS)))
	if err := s.restoreRuntimePolicy(ctx); err != nil {
		return fmt.Errorf("restore offline runtime policy: %w", err)
	}
	nodev1.RegisterNodeControlServiceServer(grpcServer, s)
	nodev1.RegisterNodeRuntimeServiceServer(grpcServer, s)
	nodev1.RegisterNodeUsageServiceServer(grpcServer, s)
	nodev1.RegisterNodeLogsServiceServer(grpcServer, s)
	accountingCtx, stopAccounting := context.WithCancel(ctx)
	quotaDone := make(chan struct{})
	go func() {
		defer close(quotaDone)
		s.runLocalQuotaScheduler(accountingCtx, quotaInterval, checkpointInterval)
	}()
	defer func() {
		stopAccounting()
		<-quotaDone
	}()
	stopHistorySampling := s.startNetworkHistorySampler(ctx)
	defer stopHistorySampling()

	errCh := make(chan error, 1)
	go func() {
		errCh <- grpcServer.Serve(listener)
	}()
	go func() {
		<-ctx.Done()
		grpcServer.GracefulStop()
	}()

	select {
	case <-ctx.Done():
		return nil
	case err := <-errCh:
		return err
	}
}

func (s *Server) Hello(context.Context, *nodev1.HelloRequest) (*nodev1.HelloResponse, error) {
	return &nodev1.HelloResponse{
		NodeId:        s.cfg.Name,
		NodeName:      s.cfg.Name,
		NodeVersion:   s.cfg.Version,
		InstallMode:   s.cfg.InstallMode,
		UpdateChannel: s.cfg.UpdateChannel,
		Runtime:       s.runtimeState("ready"),
	}, nil
}

func (s *Server) Connect(context.Context, *nodev1.ConnectRequest) (*nodev1.ConnectResponse, error) {
	s.appendLog("master connected")
	return &nodev1.ConnectResponse{
		ConnectionId: fmt.Sprintf("%s-%d", s.cfg.Name, time.Now().Unix()),
		Runtime:      s.runtimeState("connected"),
	}, nil
}

func (s *Server) Health(context.Context, *nodev1.HealthRequest) (*nodev1.HealthResponse, error) {
	s.mu.Lock()
	var accountingFailure string
	for protocol, failure := range s.localAccountingFailures {
		accountingFailure = protocol + ": " + failure
		break
	}
	s.mu.Unlock()
	if accountingFailure != "" {
		return nil, status.Error(codes.FailedPrecondition, "local accounting degraded: "+accountingFailure)
	}
	return &nodev1.HealthResponse{Runtime: s.runtimeState("healthy"), Metrics: s.metrics(true)}, nil
}

func (s *Server) StartRuntime(ctx context.Context, req *nodev1.RuntimeConfigRequest) (*nodev1.RuntimeActionResponse, error) {
	return s.applyConfig(ctx, req, "started")
}

func (s *Server) RestartRuntime(
	ctx context.Context,
	req *nodev1.RuntimeConfigRequest,
) (*nodev1.RuntimeActionResponse, error) {
	if err := s.checkpointBeforeRuntimeTransition(ctx); err != nil {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}
	s.stopAllOpenVPNRuntimes()
	s.stopAllAnyConnectRuntimes()
	s.stopAllOpenVPNTProxySpecs()
	s.stopAllOpenVPNNATSpecs()
	s.stopAllL2TPRuntimes()
	s.stopAllL2TPTProxySpecs()
	s.stopAllL2TPNATSpecs()
	s.stopAllPPTPRuntimes()
	s.stopAllPPTPTProxySpecs()
	s.stopAllPPTPNATSpecs()
	s.stopAllIKEv2Runtimes()
	s.stopAllIKEv2TProxySpecs()
	s.stopAllIKEv2NATSpecs()
	s.stopAllWireGuardRuntimes()
	s.stopAllAmneziaWGRuntimes()
	s.clearNativeSpeedLimitsLogged()
	s.xrayTransitionMu.Lock()
	_ = s.stopRuntime()
	s.xrayTransitionMu.Unlock()

	return s.applyConfig(ctx, req, "restarted")
}

func (s *Server) StopRuntime(
	ctx context.Context,
	_ *nodev1.StopRuntimeRequest,
) (*nodev1.RuntimeActionResponse, error) {
	s.xrayTransitionMu.Lock()
	defer s.xrayTransitionMu.Unlock()
	if err := s.checkpointBeforeRuntimeTransition(ctx); err != nil {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}
	if err := s.persistStoppedRuntimePolicy(); err != nil {
		return nil, status.Error(codes.FailedPrecondition, "persist stopped policy: "+err.Error())
	}
	s.stopAllOpenVPNRuntimes()
	s.stopAllAnyConnectRuntimes()
	s.stopAllOpenVPNTProxySpecs()
	s.stopAllOpenVPNNATSpecs()
	s.stopAllL2TPRuntimes()
	s.stopAllL2TPTProxySpecs()
	s.stopAllL2TPNATSpecs()
	s.stopAllPPTPRuntimes()
	s.stopAllPPTPTProxySpecs()
	s.stopAllPPTPNATSpecs()
	s.stopAllIKEv2Runtimes()
	s.stopAllIKEv2TProxySpecs()
	s.stopAllIKEv2NATSpecs()
	s.stopAllWireGuardRuntimes()
	s.stopAllAmneziaWGRuntimes()
	s.clearNativeSpeedLimitsLogged()
	_ = s.stopRuntime()

	return s.action("", "stopped"), nil
}

func (s *Server) SyncConfig(ctx context.Context, req *nodev1.RuntimeConfigRequest) (*nodev1.RuntimeActionResponse, error) {
	return s.applyConfig(ctx, req, "config synced")
}

func (s *Server) AddUser(context.Context, *nodev1.InboundUserRequest) (*nodev1.RuntimeActionResponse, error) {
	return nil, status.Error(codes.Unimplemented, "user mutations require durable config sync")
}

func (s *Server) UpdateUser(context.Context, *nodev1.InboundUserRequest) (*nodev1.RuntimeActionResponse, error) {
	return nil, status.Error(codes.Unimplemented, "user mutations require durable config sync")
}

func (s *Server) RemoveUser(context.Context, *nodev1.RemoveInboundUserRequest) (*nodev1.RuntimeActionResponse, error) {
	return nil, status.Error(codes.Unimplemented, "user mutations require durable config sync")
}

func (s *Server) Metrics(_ context.Context, request *nodev1.MetricsRequest) (*nodev1.MetricsResponse, error) {
	if request.GetNetworkIntelligenceUserId() < 0 {
		return nil, status.Error(codes.InvalidArgument, "network intelligence user ID must be nonnegative")
	}
	result := s.metrics(true)
	if request.GetIncludeNetworkIntelligence() {
		result.NetworkIntelligenceJson = s.networkIntelligenceSnapshotForUser(request.GetNetworkIntelligenceUserId())
	}
	return result, nil
}

func (s *Server) PublicIPs(context.Context, *nodev1.PublicIPsRequest) (*nodev1.PublicIPsResponse, error) {
	return &nodev1.PublicIPsResponse{}, nil
}

func (s *Server) ApplyTorProxy(ctx context.Context, req *nodev1.TorProxyRequest) (*nodev1.RuntimeActionResponse, error) {
	port := req.GetSocksPort()
	if port < 1024 || port > 65535 {
		return nil, status.Error(codes.InvalidArgument, "socks_port must be between 1024 and 65535")
	}
	country := strings.ToLower(strings.TrimSpace(req.GetExitCountry()))
	if country != "" && len(country) != 2 {
		return nil, status.Error(codes.InvalidArgument, "exit_country must be a two-letter ISO code")
	}
	torPath, err := torLookPath("tor")
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, "tor is not installed on this node")
	}
	proxyDir := filepath.Join(s.cfg.DataDir, "tor", strconv.FormatUint(uint64(port), 10))
	if err := os.MkdirAll(filepath.Join(proxyDir, "data"), 0700); err != nil {
		return nil, err
	}
	torrc := torConfig(port, country, req.GetStrictExit(), filepath.Join(proxyDir, "data"))
	torrcPath := filepath.Join(proxyDir, "torrc")
	if err := os.WriteFile(torrcPath, []byte(torrc), 0600); err != nil {
		return nil, err
	}

	cmd := torCommandContext(context.Background(), torPath, "-f", torrcPath)
	cmd.Stdout = logWriter{server: s}
	cmd.Stderr = logWriter{server: s}
	if err := cmd.Start(); err != nil {
		s.appendLog("failed to start tor proxy: " + err.Error())
		return nil, err
	}

	s.mu.Lock()
	if previous := s.torProxies[port]; previous != nil && previous.Process != nil {
		_ = previous.Process.Kill()
	}
	s.torProxies[port] = cmd
	s.mu.Unlock()

	if err := torReadyCheck(ctx, port, 15*time.Second); err != nil {
		s.mu.Lock()
		if s.torProxies[port] == cmd {
			delete(s.torProxies, port)
		}
		s.mu.Unlock()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		return nil, status.Error(codes.FailedPrecondition, "tor SOCKS port is not ready: "+err.Error())
	}

	go func() {
		err := cmd.Wait()
		s.mu.Lock()
		if s.torProxies[port] == cmd {
			delete(s.torProxies, port)
		}
		s.mu.Unlock()
		if err != nil {
			s.appendLog("tor proxy stopped: " + err.Error())
		} else {
			s.appendLog("tor proxy stopped")
		}
	}()

	message := fmt.Sprintf("tor proxy started on 127.0.0.1:%d", port)
	if country != "" {
		message += " exit=" + country
	}
	return s.action(req.GetOperationId(), message), nil
}

func (s *Server) CollectOnlineUsers(context.Context, *nodev1.Empty) (*nodev1.OnlineUsersResponse, error) {
	return &nodev1.OnlineUsersResponse{}, nil
}

func (s *Server) CollectUserUsage(
	ctx context.Context,
	req *nodev1.CollectUsageRequest,
) (*nodev1.UserUsageBatch, error) {
	if req.GetCanRefreshAccounting() {
		needed, err := s.accountingReflectionRefreshNeeded()
		if err != nil {
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		}
		if needed {
			return nil, status.Error(codes.ResourceExhausted, errLocalUsageDeliveryCapacity.Error())
		}
	}
	if err := s.applyAccountingReflections(req.GetAccountingReflections()); err != nil {
		return nil, status.Error(codes.FailedPrecondition, "refresh accounting reflection: "+err.Error())
	}
	batch, err := s.collectUserUsageWithWireGuard(ctx, req)
	if err != nil {
		return nil, err
	}
	if err := s.recordLocalUsageDelivery(batch.GetBatchId()); err != nil {
		s.recordLocalAccountingHealth("delivery", err)
		if errors.Is(err, errLocalUsageDeliveryCapacity) {
			return nil, status.Error(codes.ResourceExhausted, err.Error())
		}
		return nil, err
	}
	s.recordLocalAccountingHealth("delivery", nil)
	return s.withNativeTrafficSpeeds(batch, time.Now()), nil
}

func (s *Server) AckUserUsage(
	ctx context.Context,
	req *nodev1.AckUsageRequest,
) (*nodev1.AckUsageResponse, error) {
	batchID := strings.TrimSpace(req.GetBatchId())
	if batchID == "" {
		return &nodev1.AckUsageResponse{Acknowledged: false}, nil
	}

	// Try OpenVPN ACK
	if strings.HasPrefix(batchID, "openvpn-") {
		return s.ackOpenVPNUserUsage(ctx, req)
	}

	// Try L2TP ACK
	if strings.HasPrefix(batchID, "l2tp-") {
		return s.ackL2TPUserUsage(ctx, req)
	}

	// Try PPTP ACK
	if strings.HasPrefix(batchID, "pptp-") {
		return s.ackPPTPUserUsage(ctx, req)
	}

	// Try Xray ACK
	if strings.HasPrefix(batchID, "xray-") {
		return s.ackXrayUserUsage(ctx, req)
	}

	// Try WireGuard ACK
	if strings.HasPrefix(batchID, "wireguard-") {
		return s.ackWireGuardUserUsage(ctx, req)
	}
	if strings.HasPrefix(batchID, "amneziawg-") {
		return s.ackAmneziaWGUserUsage(ctx, req)
	}
	if strings.HasPrefix(batchID, "ikev2-") {
		return s.ackIKEv2UserUsage(ctx, req)
	}
	if strings.HasPrefix(batchID, "anyconnect-") {
		return s.ackAnyConnectUserUsage(ctx, req)
	}

	// Try combined OpenVPN/Xray + WireGuard ACK
	if strings.HasPrefix(batchID, "combined-") {
		return s.ackCombinedUserUsage(ctx, req)
	}

	// Try merged batch ACK
	if strings.HasPrefix(batchID, "merged-") {
		return s.ackMergedUserUsage(ctx, req)
	}

	// Unknown batch ID format
	return &nodev1.AckUsageResponse{Acknowledged: false}, nil
}

func (s *Server) CollectOutboundUsage(ctx context.Context, req *nodev1.CollectUsageRequest) (*nodev1.OutboundUsageBatch, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	s.xrayOutboundUsageMu.Lock()
	defer s.xrayOutboundUsageMu.Unlock()

	if err := s.ensureXrayOutboundUsageStateLoadedLocked(); err != nil {
		return nil, err
	}

	// If there's a pending batch, return it (waiting for ACK)
	if s.xrayOutboundUsagePending != nil {
		return xrayOutboundUsageBatchProto(s.xrayOutboundUsagePending), nil
	}

	// Check if Xray runtime is running
	s.mu.Lock()
	xrayRunning := s.lastRuntime != nil
	xrayPath := s.cfg.XrayPath
	xrayAPIPort := s.cfg.XrayAPIPort
	xrayGeneration := s.xrayRuntimeGeneration
	s.mu.Unlock()

	if !xrayRunning {
		return &nodev1.OutboundUsageBatch{
			BatchId: fmt.Sprintf("outbound-%d", time.Now().Unix()),
		}, nil
	}

	// Query Xray stats via CLI with outbound pattern
	client := s.cachedXrayStatsClient(xrayPath, xrayAPIPort)

	stats, err := client.queryStats(ctx, "outbound>>>", false)
	if err != nil {
		s.appendLog("xray outbound stats query failed: " + err.Error())
		return &nodev1.OutboundUsageBatch{
			BatchId: fmt.Sprintf("outbound-%d", time.Now().Unix()),
		}, nil
	}

	if s.xrayOutboundUsageBaseline == nil {
		s.xrayOutboundUsageBaseline = make(map[string]uint64)
	}

	nextBaseline := make(map[string]uint64, len(s.xrayOutboundUsageBaseline))
	for key, value := range s.xrayOutboundUsageBaseline {
		nextBaseline[key] = value
	}

	byTag, nextBaseline := xrayOutboundUsageDeltas(
		stats,
		s.xrayOutboundUsageBaseline,
		nextBaseline,
		s.xrayOutboundUsageGeneration,
		xrayGeneration,
	)

	// A process generation is part of the counter identity. Persist it even
	// when this sample has no traffic, so the first later counter is not
	// compared with the previous Xray process.
	s.xrayOutboundUsageGeneration = xrayGeneration

	if len(byTag) == 0 {
		if err := s.persistXrayOutboundUsageStateLocked(); err != nil {
			return nil, err
		}
		return &nodev1.OutboundUsageBatch{
			BatchId: fmt.Sprintf("outbound-%d", time.Now().Unix()),
		}, nil
	}

	samples := make([]xrayOutboundUsageSample, 0, len(byTag))
	for tag, traffic := range byTag {
		if traffic.Up == 0 && traffic.Down == 0 {
			continue
		}
		samples = append(samples, xrayOutboundUsageSample{
			Tag:  tag,
			Up:   traffic.Up,
			Down: traffic.Down,
		})
	}

	pending := &xrayOutboundUsagePendingBatch{
		BatchID:      fmt.Sprintf("outbound-%d", time.Now().UTC().UnixNano()),
		Generation:   xrayGeneration,
		Samples:      samples,
		NextBaseline: nextBaseline,
	}

	s.xrayOutboundUsagePending = pending

	if err := s.persistXrayOutboundUsageStateLocked(); err != nil {
		s.xrayOutboundUsagePending = nil
		return nil, err
	}

	return xrayOutboundUsageBatchProto(pending), nil
}

func (s *Server) AckOutboundUsage(ctx context.Context, req *nodev1.AckUsageRequest) (*nodev1.AckUsageResponse, error) {
	batchID := strings.TrimSpace(req.GetBatchId())
	if batchID == "" {
		return &nodev1.AckUsageResponse{Acknowledged: false}, nil
	}

	s.xrayOutboundUsageMu.Lock()
	defer s.xrayOutboundUsageMu.Unlock()

	if err := s.ensureXrayOutboundUsageStateLoadedLocked(); err != nil {
		return nil, err
	}

	pending := s.xrayOutboundUsagePending

	if pending == nil || pending.BatchID != batchID {
		return &nodev1.AckUsageResponse{Acknowledged: false}, nil
	}

	previousBaseline := s.xrayOutboundUsageBaseline

	s.xrayOutboundUsageBaseline = pending.NextBaseline
	s.xrayOutboundUsageGeneration = pending.Generation
	s.xrayOutboundUsagePending = nil

	if err := s.persistXrayOutboundUsageStateLocked(); err != nil {
		s.xrayOutboundUsageBaseline = previousBaseline
		s.xrayOutboundUsagePending = pending
		return nil, err
	}

	return &nodev1.AckUsageResponse{Acknowledged: true}, nil
}

func xrayOutboundUsageBatchProto(pending *xrayOutboundUsagePendingBatch) *nodev1.OutboundUsageBatch {
	if pending == nil {
		return &nodev1.OutboundUsageBatch{}
	}

	stats := make([]*nodev1.OutboundUsageSample, 0, len(pending.Samples))
	for _, sample := range pending.Samples {
		stats = append(stats, &nodev1.OutboundUsageSample{
			Tag:  sample.Tag,
			Up:   sample.Up,
			Down: sample.Down,
		})
	}

	return &nodev1.OutboundUsageBatch{
		BatchId: pending.BatchID,
		Stats:   stats,
	}
}

func (s *Server) StreamLogs(req *nodev1.StreamLogsRequest, stream grpc.ServerStreamingServer[nodev1.LogLine]) error {
	lines := s.snapshotLogs()
	max := int(req.GetMaxLines())
	if max <= 0 || max > len(lines) {
		max = len(lines)
	}
	lines = lines[len(lines)-max:]
	for _, line := range lines {
		if err := stream.Send(&nodev1.LogLine{
			StreamId:      req.GetStreamId(),
			Line:          line,
			EmittedAtUnix: time.Now().Unix(),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) applyConfig(ctx context.Context, req *nodev1.RuntimeConfigRequest, message string) (*nodev1.RuntimeActionResponse, error) {
	configJSON := req.GetConfigJson()
	if strings.TrimSpace(configJSON) == "" {
		return nil, status.Error(codes.InvalidArgument, "config_json is required")
	}

	// Validate the API endpoint in the incoming runtime config before touching
	// disk or runtime state. This must not change the effective collector port.
	if _, _, err := xrayAPIPortFromRuntimeConfig(configJSON); err != nil {
		return nil, status.Error(codes.InvalidArgument, "xray api port: "+err.Error())
	}
	// Serialize the checkpoint, guarded durable policy and live/core transition.
	// A concurrent config request must not publish a policy out of apply order.
	s.xrayTransitionMu.Lock()
	defer s.xrayTransitionMu.Unlock()
	// Capture old runtime counters before a config changes its API port or
	// replaces the process. Refuse a controlled reset if durability failed.
	checkpointCtx, cancelCheckpoint := context.WithTimeout(ctx, 2*time.Second)
	checkpointErr := s.checkpointXrayAccounting(checkpointCtx)
	cancelCheckpoint()
	if checkpointErr != nil {
		s.recordLocalAccountingHealth("xray", checkpointErr)
		return nil, status.Error(codes.FailedPrecondition, "checkpoint before runtime change: "+checkpointErr.Error())
	}
	guarded, err := s.guardOfflineRuntimePolicy(req)
	if err != nil {
		s.recordLocalAccountingHealth("policy", err)
		return nil, status.Error(codes.FailedPrecondition, "evaluate durable offline quota: "+err.Error())
	}
	req = guarded
	configJSON = req.GetConfigJson()
	if err := s.validateXrayRuntimeConfig(ctx, configJSON); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	_, coreErr := os.Stat(s.cfg.XrayPath)
	var recovery *runtimePolicySnapshot
	if coreErr == nil {
		recovery = s.xrayPortRecoveryPolicy(req)
	}
	// Persist the exact guarded policy that will be activated. Persisting the
	// unguarded panel policy first would let a node restart offline and restore
	// credentials that the durable quota guard had just denied.
	// A port-only change preserves that access policy, so the prior revision
	// can remain durable until the replacement confirms startup.
	if recovery == nil {
		if err := s.persistRuntimePolicy(req); err != nil {
			s.recordLocalAccountingHealth("policy", err)
			return nil, status.Error(codes.FailedPrecondition, "persist offline policy: "+err.Error())
		}
		s.recordLocalAccountingHealth("policy", nil)
	}

	if err := os.MkdirAll(s.cfg.DataDir, 0755); err != nil {
		return nil, err
	}

	configPath := filepath.Join(s.cfg.DataDir, "xray-config.json")
	liveApplied, err := s.tryLiveXrayUserAdditions(ctx, configJSON)
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}
	if err := writeAccountingState(configPath, []byte(configJSON)); err != nil {
		return nil, err
	}

	// Only after the exact runtime config has been persisted may its
	// API_INBOUND port become authoritative for stats/online collectors.
	if _, _, err := s.syncXrayAPIPortFromRuntimeConfig(configJSON); err != nil {
		return nil, status.Error(codes.InvalidArgument, "xray api port: "+err.Error())
	}

	s.mu.Lock()
	s.lastConfig = configPath
	s.mu.Unlock()

	if coreErr == nil {
		if !liveApplied {
			// Complete the transition even if the requesting RPC expires at
			// this boundary. A failed port-only update keeps the prior policy.
			if err := s.startXray(context.Background(), configPath); err != nil {
				if recovery != nil {
					if recoveryErr := s.recoverXrayPortChange(configPath, recovery); recoveryErr != nil {
						return nil, status.Errorf(codes.Internal, "start xray: %v; recover previous revision: %v", err, recoveryErr)
					}
					s.appendLog("restored previous Xray revision after failed port change")
					return nil, status.Errorf(codes.Internal, "start xray: %v; restored previous revision %d", err, recovery.Revision)
				}
				return nil, status.Error(codes.Internal, "start xray: "+err.Error())
			}
			if recovery != nil {
				if err := s.persistRuntimePolicy(req); err != nil {
					s.recordLocalAccountingHealth("policy", err)
					return nil, status.Error(codes.FailedPrecondition, "persist offline policy: "+err.Error())
				}
				s.recordLocalAccountingHealth("policy", nil)
			}
			if err := s.markRestoredXrayRevocations(req.GetOvRuntimeJson(), configJSON); err != nil {
				return nil, status.Error(codes.Internal, err.Error())
			}
		}
		if liveApplied {
			message += " with live Xray users; runtime retained"
		} else {
			message += " and runtime started"
		}
	} else {
		message += "; xray binary is not installed yet"
	}

	if err := s.applyNativeRuntime(req.GetOvRuntimeJson()); err != nil {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}

	s.mu.Lock()
	if req.GetDesiredRevision() > s.appliedRev {
		s.appliedRev = req.GetDesiredRevision()
	}
	s.mu.Unlock()

	return s.action(req.GetOperationId(), message), nil
}
func (s *Server) startXray(ctx context.Context, configPath string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	port, checkRPC, err := xrayStartupRPC(configPath)
	if err != nil {
		return err
	}
	var identity [16]byte
	if _, err := rand.Read(identity[:]); err != nil {
		return fmt.Errorf("create xray runtime generation: %w", err)
	}
	if err := s.stopRuntime(); err != nil {
		return fmt.Errorf("stop prior xray: %w", err)
	}
	cmd := xrayCommandContext(context.Background(), s.cfg.XrayPath, "run", "-config", configPath)
	cmd.Env = append(cmd.Environ(), "XRAY_LOCATION_ASSET="+s.cfg.XrayAssetsDir)
	cmd.Stdout = logWriter{server: s}
	cmd.Stderr = logWriter{server: s}
	if err := cmd.Start(); err != nil {
		s.appendLog("failed to start xray: " + err.Error())
		return err
	}
	exit := &xrayRuntimeExit{done: make(chan struct{})}
	s.mu.Lock()
	s.lastRuntime = cmd
	s.lastRuntimeExit = exit
	s.xrayRuntimeGeneration = fmt.Sprintf("%x", identity)
	s.mu.Unlock()
	go func() {
		err := cmd.Wait()
		exit.err = err
		s.mu.Lock()
		if s.lastRuntime == cmd {
			s.lastRuntime = nil
			s.lastRuntimeExit = nil
		}
		s.mu.Unlock()
		close(exit.done)
		if err != nil {
			s.appendLog("xray runtime stopped: " + err.Error())
		} else {
			s.appendLog("xray runtime stopped")
		}
	}()
	// Once a durable transition has spawned the replacement, a short sampling
	// or RPC deadline must not kill it. Confirmation has its own bounded window.
	if err := s.waitXrayStartup(context.Background(), exit, port, checkRPC); err != nil {
		stopErr := s.stopRuntime()
		return errors.Join(err, stopErr)
	}
	s.appendLog("xray runtime started")
	return nil
}

func (s *Server) stopRuntime() error {
	s.mu.Lock()
	cmd := s.lastRuntime
	exit := s.lastRuntimeExit
	s.mu.Unlock()
	if cmd == nil || cmd.Process == nil {
		s.mu.Lock()
		if s.lastRuntime == cmd {
			s.lastRuntime = nil
			s.lastRuntimeExit = nil
		}
		s.mu.Unlock()
		return nil
	}
	err := cmd.Process.Kill()
	if errors.Is(err, os.ErrProcessDone) {
		err = nil
	}
	if err != nil {
		return err
	}
	if exit != nil {
		select {
		case <-exit.done:
		case <-time.After(2 * time.Second):
			return errors.Join(err, fmt.Errorf("timed out waiting for previous Xray process to exit"))
		}
	}
	s.mu.Lock()
	if s.lastRuntime == cmd {
		s.lastRuntime = nil
		s.lastRuntimeExit = nil
	}
	s.mu.Unlock()
	return err
}

func (s *Server) action(operationID, message string) *nodev1.RuntimeActionResponse {
	s.appendLog(message)
	return &nodev1.RuntimeActionResponse{
		OperationId: operationID,
		Accepted:    true,
		Runtime:     s.runtimeState(message),
		Message:     message,
	}
}

func (s *Server) runtimeState(message string) *nodev1.RuntimeState {
	s.mu.Lock()
	started := s.lastRuntime != nil
	applied := s.appliedRev
	torProxyCount := len(s.torProxies)
	s.mu.Unlock()
	capabilities := []string{"config_revision", "logs", "metrics", "full_config_sync", "durable_user_config_sync"}
	if _, err := torLookPath("tor"); err == nil {
		capabilities = append(capabilities, "tor_proxy")
	}
	if torProxyCount > 0 {
		capabilities = append(capabilities, "tor_proxy_running")
	}
	return &nodev1.RuntimeState{
		Connected:       true,
		Started:         started,
		CoreVersion:     xrayVersion(s.cfg.XrayPath),
		NodeVersion:     s.cfg.Version,
		InstallMode:     s.cfg.InstallMode,
		UpdateChannel:   s.cfg.UpdateChannel,
		Message:         message,
		Capabilities:    capabilities,
		AppliedRevision: applied,
	}
}

func waitForTorSOCKSReady(ctx context.Context, port uint32, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for {
		conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.FormatUint(uint64(port), 10)), 250*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return nil
		}
		lastErr = err
		if time.Now().After(deadline) {
			return lastErr
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func torConfig(port uint32, country string, strict bool, dataDir string) string {
	lines := []string{
		"SocksPort 127.0.0.1:" + strconv.FormatUint(uint64(port), 10),
		"DataDirectory " + dataDir,
		"Log notice stdout",
	}
	if country != "" {
		lines = append(lines, "ExitNodes {"+country+"}")
		if strict {
			lines = append(lines, "StrictNodes 1")
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

func (s *Server) metrics(includeRuntime bool) *nodev1.MetricsResponse {
	system := &nodev1.SystemMetrics{CpuCores: int32(runtime.NumCPU()), UptimeSeconds: uint64(time.Since(s.startedAt).Seconds())}
	if infos, err := cpu.Info(); err == nil && len(infos) > 0 {
		system.CpuFrequencyHz = infos[0].Mhz * 1000 * 1000
	}
	if percents, err := cpu.Percent(0, false); err == nil && len(percents) > 0 {
		system.CpuUsagePercent = percents[0]
	}
	if vm, err := mem.VirtualMemory(); err == nil {
		system.MemoryUsed = vm.Used
		system.MemoryTotal = vm.Total
		system.MemoryUsagePercent = vm.UsedPercent
	}
	if uptime, err := host.Uptime(); err == nil {
		system.UptimeSeconds = uptime
	}
	res := &nodev1.MetricsResponse{System: system, Transfer: s.transferMetrics(), SampledAtUnix: time.Now().Unix(), Accounting: s.accountingHealth()}
	if includeRuntime {
		res.Runtime = s.runtimeState("metrics collected")
	}
	return res
}

func (s *Server) transferMetrics() *nodev1.TransferMetrics {
	now := time.Now()
	counters, err := gopsnet.IOCounters(false)
	if err != nil || len(counters) == 0 {
		return &nodev1.TransferMetrics{}
	}
	sample := transferSample{sampledAt: now}
	for _, counter := range counters {
		sample.sent += counter.BytesSent
		sample.received += counter.BytesRecv
	}

	s.mu.Lock()
	previous := s.lastTransferSample
	s.lastTransferSample = &sample
	s.mu.Unlock()

	if previous == nil || !sample.sampledAt.After(previous.sampledAt) {
		return &nodev1.TransferMetrics{}
	}
	elapsed := sample.sampledAt.Sub(previous.sampledAt).Seconds()
	if elapsed <= 0 {
		return &nodev1.TransferMetrics{}
	}
	return &nodev1.TransferMetrics{
		UplinkTotal:   sample.sent,
		DownlinkTotal: sample.received,
		UploadSpeed:   bytesPerSecond(previous.sent, sample.sent, elapsed),
		DownloadSpeed: bytesPerSecond(previous.received, sample.received, elapsed),
	}
}

func bytesPerSecond(previous, current uint64, seconds float64) uint64 {
	if current < previous || seconds <= 0 {
		return 0
	}
	return uint64(float64(current-previous) / seconds)
}

func xrayVersion(path string) string {
	if strings.TrimSpace(path) == "" {
		return ""
	}
	out, err := exec.Command(path, "-version").Output()
	if err != nil {
		return ""
	}
	fields := strings.Fields(string(out))
	if len(fields) >= 2 && strings.EqualFold(fields[0], "Xray") {
		return fields[1]
	}
	return ""
}

func (s *Server) appendLog(line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.logs = append(s.logs, time.Now().Format(time.RFC3339)+" "+line)
	if len(s.logs) > 1000 {
		s.logs = append([]string(nil), s.logs[len(s.logs)-1000:]...)
	}
}

func (s *Server) snapshotLogs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.logs...)
}

type logWriter struct {
	server *Server
}

func (w logWriter) Write(p []byte) (int, error) {
	for _, line := range strings.Split(string(p), "\n") {
		w.server.appendLog(line)
	}
	return len(p), nil
}
