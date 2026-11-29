package main

import (
	"flag"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"ec2viewer/model"
	"ec2viewer/ui"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

var (
	awsctrlPath string
	logPath     string
)

func main() {
	// CLI: allow setting logfile path (default: <exe dir>/app.log)
	flag.StringVar(&logPath, "logfile", "", "log file path (default: app.log next to the executable)")
	flag.Parse()
	if logPath == "" {
		logPath = filepath.Join(exeDir(), "app.log")
	}
	// initialize logger; if that fails (e.g. read-only location), fall back to a temp file
	f, lg, s, err := initLogger(logPath)
	if err != nil {
		if tmpPath := filepath.Join(os.TempDir(), "ec2viewer_app.log"); tmpPath != logPath {
			if f2, lg2, s2, err2 := initLogger(tmpPath); err2 == nil {
				f, lg, s, err = f2, lg2, s2, nil
			}
		}
	}
	if err != nil {
		fatalStartup(fmt.Sprintf("cannot initialize logger %s: %v", logPath, err))
	}
	logFile = f
	logger = lg
	sugar = s
	defer func() {
		_ = f.Close()
		_ = logger.Sync()
	}()

	// Load .env (prefer the directory next to the executable)
	if err := checkConfig(); err != nil {
		fatalStartup(err.Error())
	}

	state := &ui.AppState{Logger: sugar}
	state.Profiles = loadAwsProfiles()
	state.ProfileMenuItems = make([]widget.Clickable, len(state.Profiles))
	if len(state.Profiles) > 0 {
		state.SelectedProfile = state.Profiles[0]
	}
	state.TableList.Axis = layout.Vertical
	state.CfnRelated.Value = true
	state.SGDelPending = -1
	state.SGCreateAttach.Value = true
	state.OnRowDetail = func(instanceID string) {
		handleDetail(state, instanceID)
	}

	go func() {
		w := new(app.Window)
		w.Option(app.Title("EC2 Instances Viewer"))
		w.Option(app.Size(unit.Dp(1020), unit.Dp(500)))
		if err := run(w, state); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}()
	app.Main()
}

// fatalStartup logs msg, shows it to the user and exits. Used before the
// window opens, where the error would otherwise be lost on Windows.
func fatalStartup(msg string) {
	logErrorf("startup failed: %s", msg)
	if logger != nil {
		_ = logger.Sync()
	}
	showStartupError("EC2 Instances Viewer", msg)
	os.Exit(1)
}

// run is the window event loop
func run(w *app.Window, state *ui.AppState) error {
	th := material.NewTheme()
	var ops op.Ops
	cfnDone := make(chan model.CfnResult, 1)

	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)

			// View tabs; the Batch tab loads on first open
			if state.TabEC2Btn.Clicked(gtx) && state.ActiveTab != ui.TabEC2 {
				state.ActiveTab = ui.TabEC2
				state.ErrMsg, state.InfoMsg = "", ""
			}
			if state.TabBatchBtn.Clicked(gtx) && state.ActiveTab != ui.TabBatch {
				state.ActiveTab = ui.TabBatch
				state.ErrMsg, state.InfoMsg = "", ""
				if !state.BatchLoaded {
					handleBatchRefresh(state)
				}
			}

			if state.TabSubnetBtn.Clicked(gtx) && state.ActiveTab != ui.TabSubnet {
				state.ActiveTab = ui.TabSubnet
				state.ErrMsg, state.InfoMsg = "", ""
				if !state.SubnetLoaded {
					handleSubnetRefresh(state)
				}
			}

			if state.TabS3Btn.Clicked(gtx) && state.ActiveTab != ui.TabS3 {
				state.ActiveTab = ui.TabS3
				state.ErrMsg, state.InfoMsg = "", ""
				if !state.S3Loaded {
					handleS3Refresh(state)
				}
			}

			// S3 view: Refresh, bucket click, or Enter in the prefix box
			if state.S3RefreshBtn.Clicked(gtx) {
				handleS3Refresh(state)
			}
			for i := range state.S3BucketBtns {
				if state.S3BucketBtns[i].Clicked(gtx) && i < len(state.S3Buckets) {
					handleS3SelectBucket(state, state.S3Buckets[i].Name)
					break // the handler may replace the button slice
				}
			}
			for {
				ev, ok := state.S3PrefixEd.Update(gtx)
				if !ok {
					break
				}
				if _, ok := ev.(widget.SubmitEvent); ok && state.S3SelectedBucket != "" {
					handleS3SelectBucket(state, state.S3SelectedBucket)
				}
			}

			// Subnets view: Refresh button or Enter in the VPC filter box
			if state.SubnetRefreshBtn.Clicked(gtx) {
				handleSubnetRefresh(state)
			}
			for {
				ev, ok := state.SubnetVpcEd.Update(gtx)
				if !ok {
					break
				}
				if _, ok := ev.(widget.SubmitEvent); ok {
					handleSubnetRefresh(state)
				}
			}

			// AWS Batch view
			if state.BatchRefreshBtn.Clicked(gtx) {
				handleBatchRefresh(state)
			}
			for i := range state.BatchQueueBtns {
				if state.BatchQueueBtns[i].Clicked(gtx) && i < len(state.BatchQueues) {
					handleBatchSelectQueue(state, state.BatchQueues[i].Name)
					break
				}
			}

			// Handle "Fetch" button press
			if state.FetchBtn.Clicked(gtx) {
				handleFetch(state)
			}

			// Handle "Execute" button press
			if state.ExecuteBtn.Clicked(gtx) && state.HasStatusChanges() {
				handleExecute(state)
			}

			// Handle "Cost" button press
			if state.CostBtn.Clicked(gtx) {
				handleCost(state)
			}

			// CloudFormation generation: start in the background, pick up the result when done
			if state.CfnBtn.Clicked(gtx) {
				startCfn(state, cfnDone, w.Invalidate)
			}
			select {
			case r := <-cfnDone:
				applyCfnResult(state, r)
			default:
			}
			if state.CfnCopyBtn.Clicked(gtx) {
				handleCfnCopy(state)
			}
			if state.CfnSaveBtn.Clicked(gtx) {
				handleCfnSave(state)
			}

			// Security group editing
			if state.SGEditBtn.Clicked(gtx) {
				handleSGOpen(state)
			}
			if state.SGApplyBtn.Clicked(gtx) {
				handleSGApply(state)
			}
			for i := range state.SGSelectBtns {
				if state.SGSelectBtns[i].Clicked(gtx) && i < len(state.SGAttached) {
					handleSGSelect(state, state.SGAttached[i])
					break // handlers replace the button slices
				}
			}
			for i := range state.SGRuleDelBtns {
				if state.SGRuleDelBtns[i].Clicked(gtx) {
					handleSGDelete(state, i)
					break
				}
			}
			if state.SGDirBtn.Clicked(gtx) {
				handleSGToggleDir(state)
			}
			if state.SGProtoBtn.Clicked(gtx) {
				handleSGCycleProto(state)
			}
			if state.SGAddBtn.Clicked(gtx) {
				handleSGAdd(state)
			}
			if state.SGCreateBtn.Clicked(gtx) {
				handleSGCreate(state)
			}
			for i := range state.SGGroupDelBtns {
				if state.SGGroupDelBtns[i].Clicked(gtx) {
					handleSGDeleteGroup(state, i)
					break
				}
			}

			// update search query each frame; mark dirty when changed
			newQuery := strings.TrimSpace(state.SearchEditor.Text())
			if newQuery != state.SearchQuery {
				state.SearchQuery = newQuery
				state.VisibleDirty = true
			}
			// search is live; editing `SearchEditor` already marks `VisibleDirty`

			// Main layout: top bar + message + the active tab's view
			topBar := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return ui.LayoutTopBar(gtx, th, state)
			})
			message := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if state.ErrMsg != "" {
					return ui.LayoutMessage(gtx, th, state.ErrMsg, color.NRGBA{R: 220, G: 50, B: 50, A: 255})
				}
				if state.InfoMsg != "" {
					return ui.LayoutMessage(gtx, th, state.InfoMsg, color.NRGBA{R: 50, G: 50, B: 200, A: 255})
				}
				return layout.Dimensions{}
			})
			if state.ActiveTab == ui.TabBatch {
				layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					topBar,
					message,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return ui.LayoutBatchView(gtx, th, state)
					}),
				)
				e.Frame(gtx.Ops)
				continue
			}
			if state.ActiveTab == ui.TabS3 {
				layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					topBar,
					message,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return ui.LayoutS3View(gtx, th, state)
					}),
				)
				e.Frame(gtx.Ops)
				continue
			}
			if state.ActiveTab == ui.TabSubnet {
				layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					topBar,
					message,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return ui.LayoutSubnetView(gtx, th, state)
					}),
				)
				e.Frame(gtx.Ops)
				continue
			}
			layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				topBar,
				message,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return ui.LayoutSearchBar(gtx, th, state)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return ui.LayoutCostPanel(gtx, th, state)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return ui.LayoutDetailPanel(gtx, th, state)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return ui.LayoutSGPanel(gtx, th, state)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return ui.LayoutCfnPanel(gtx, th, state)
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return ui.LayoutTable(gtx, th, state)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return ui.LayoutFooter(gtx, th, state)
				}),
			)

			e.Frame(gtx.Ops)
		}
	}
}

// initLogger opens the given path for append (creating if missing) and
// returns a zap Logger and SugaredLogger that write to that file.
func initLogger(path string) (*os.File, *zap.Logger, *zap.SugaredLogger, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, nil, nil, err
	}
	encCfg := zap.NewProductionEncoderConfig()
	encCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	encoder := zapcore.NewJSONEncoder(encCfg)
	writeSyncer := zapcore.AddSync(f)
	core := zapcore.NewCore(encoder, writeSyncer, zapcore.DebugLevel)
	lg := zap.New(core)
	s := lg.Sugar()
	return f, lg, s, nil
}
