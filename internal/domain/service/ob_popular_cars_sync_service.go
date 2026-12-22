package service

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"idac-haruka-bot/internal/config"
	"idac-haruka-bot/internal/domain/entity"
	"idac-haruka-bot/internal/domain/port"
	"idac-haruka-bot/pkg/logger"
)

type OBPopularCarsSyncService struct {
	popularCarsCfg config.PopularCarsSyncConfig
	notifier       port.Notifier
	// internal service
	obSyncService *OBSyncService
	// db repositories
	channelRepo port.OBChannelConfigRepository
	carRepo     port.CarRepository
	// clients
	segaClient port.SegaIDACClient
}

func NewOBPopularCarsSyncService(
	cfg config.PopularCarsSyncConfig,
	notifier port.Notifier,
	obSyncService *OBSyncService,
	carRepo port.CarRepository,
	channelRepo port.OBChannelConfigRepository,
	segaClient port.SegaIDACClient) *OBPopularCarsSyncService {
	return &OBPopularCarsSyncService{
		popularCarsCfg: cfg,
		notifier:       notifier,
		obSyncService:  obSyncService,
		carRepo:        carRepo,
		channelRepo:    channelRepo,
		segaClient:     segaClient,
	}
}

func (s *OBPopularCarsSyncService) GetOBPopularCarsPages(ctx context.Context, limit int, area string) ([]string, error) {
	areaInput := strings.ToLower(area)
	if areaInput == "" {
		areaInput = "all"
	}
	if val, ok := entity.AreaAliases[areaInput]; ok {
		area = val
	}
	areaName := area
	if val, ok := entity.AreaDisplayNameByCode[areaName]; ok {
		areaName = val
	}

	view, err := s.GetPopularCars(ctx, area, limit)
	if err != nil {
		return nil, err
	}
	if view.TotalSampled == 0 {
		return []string{fmt.Sprintf("# Initial D Rankings (Online Battle)\n🌎 : %s\n\nNo records found.", areaName)}, nil
	}
	return FormatOBPopularCarsPages(view), nil
}

// GetPopularCars samples the top `limit` Online Battle players for an area, groups their
// cars by base spec -> style -> model code, and returns the counts sorted for
// stable rendering. An empty view (TotalSampled == 0) is a valid, non-error
// "no data" result.
func (s *OBPopularCarsSyncService) GetPopularCars(ctx context.Context, area string, limit int) (*entity.OBPopularCarsView, error) {
	currentRound, err := s.segaClient.GetCurrentRound(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := s.segaClient.GetListOBRanking(ctx, strconv.Itoa(currentRound), area)
	if err != nil {
		return nil, err
	}
	view := &entity.OBPopularCarsView{Round: currentRound}
	if resp == nil || len(resp.Records) == 0 {
		return view, nil
	}
	view.CalcDate = resp.CalcDate

	baseSpecMap, err := s.carRepo.GetBaseSpecMap(ctx)
	if err != nil {
		return nil, err
	}

	if limit <= 0 || limit > len(resp.Records) {
		limit = len(resp.Records)
	}

	// specStyleMap: baseSpec -> style -> modelCode -> *carStat
	type carStat struct {
		Name  string
		Count int
	}
	specStyleMap := make(map[string]map[string]map[string]*carStat)
	totalSampled := 0

	for j := 0; j < limit; j++ {
		carName := strings.TrimSpace(resp.Records[j].CarName)
		if carName == "" {
			continue
		}
		// Parse "FL5[DH]" -> modelCode="FL5", style="DH"
		bracketStart := strings.Index(carName, "[")
		bracketEnd := strings.Index(carName, "]")
		var modelCode, style string
		if bracketStart != -1 && bracketEnd != -1 && bracketEnd > bracketStart {
			modelCode = strings.TrimSpace(carName[:bracketStart])
			style = strings.ToUpper(strings.TrimSpace(carName[bracketStart+1 : bracketEnd]))
		} else {
			modelCode = carName
			style = "Unknown"
		}

		specInfo, ok := baseSpecMap[modelCode]
		if ok {
			modelCode = specInfo.ModelCode // normalize aliases -> canonical code
		}
		baseSpec := "Unknown"
		if ok {
			baseSpec = specInfo.BaseSpec
		}

		if specStyleMap[baseSpec] == nil {
			specStyleMap[baseSpec] = make(map[string]map[string]*carStat)
		}
		if specStyleMap[baseSpec][style] == nil {
			specStyleMap[baseSpec][style] = make(map[string]*carStat)
		}
		if specStyleMap[baseSpec][style][modelCode] == nil {
			specStyleMap[baseSpec][style][modelCode] = &carStat{Name: obPopularCarStatName(&specInfo, modelCode)}
		}
		specStyleMap[baseSpec][style][modelCode].Count++
		totalSampled++
	}
	view.TotalSampled = totalSampled

	// Flatten into sorted slices: base specs, then styles, then cars by count desc.
	specKeys := make([]string, 0, len(specStyleMap))
	for k := range specStyleMap {
		specKeys = append(specKeys, k)
	}
	sort.Strings(specKeys)

	for _, baseSpec := range specKeys {
		styleMap := specStyleMap[baseSpec]
		styleKeys := make([]string, 0, len(styleMap))
		for k := range styleMap {
			styleKeys = append(styleKeys, k)
		}
		sort.Strings(styleKeys)

		specGroup := entity.OBPopularCarsSpecGroup{BaseSpec: baseSpec}
		for _, style := range styleKeys {
			carMap := styleMap[style]
			cars := make([]entity.OBPopularCarStat, 0, len(carMap))
			for _, cs := range carMap {
				cars = append(cars, entity.OBPopularCarStat{Name: cs.Name, Count: cs.Count})
			}
			sort.Slice(cars, func(i, j int) bool { return cars[i].Count > cars[j].Count })
			specGroup.Styles = append(specGroup.Styles, entity.OBPopularCarsStyleGroup{Style: style, Cars: cars})
		}
		view.Specs = append(view.Specs, specGroup)
	}
	return view, nil
}

func obPopularCarStatName(carStat *entity.CarSpecInfo, defaultCode string) string {
	if carStat.Maker == "" || carStat.CarName == "" {
		return defaultCode
	}
	return fmt.Sprintf("%s %s [%s]", strings.Title(carStat.Maker), strings.Title(carStat.CarName), strings.Title(carStat.ModelCode))
}

// FormatOBPopularCarsPages renders an aggregated OB popular cars view into Discord message
// pages (top 5 cars per style, paginated at ~1900 characters). It is shared by
// the /idac ob-popular-cars command and the OB popular cars sync cron so both emit identical
// output.
func FormatOBPopularCarsPages(view *entity.OBPopularCarsView) []string {
	header := fmt.Sprintf(
		"# Initial DAC Most Used Cars (Online Battle)\n"+
			"### **Round: %d | Sample Size:** Top %d PRIDE Players\n"+
			"### Calculated at: %s (JST)\n"+
			"### ***(p.s. results are refreshed every 15 minutes.)***\n\n",
		view.Round, view.TotalSampled, view.CalcDate)

	var pages []string
	var currentMessage strings.Builder
	currentMessage.WriteString(header)

	for _, specGroup := range view.Specs {
		specEmoji := entity.SpecEmojis[specGroup.BaseSpec]
		if specEmoji == "" {
			specEmoji = "📦"
		}
		var section string
		for _, styleGroup := range specGroup.Styles {
			styleEmoji := entity.SpecEmojis[strings.ToLower(styleGroup.Style)]
			// Limit to top 5 cars per style.
			carParts := make([]string, 0, 5)
			for idx, c := range styleGroup.Cars {
				if idx >= 5 {
					break
				}
				carParts = append(carParts, fmt.Sprintf("- %s (%d)", c.Name, c.Count))
			}
			section += fmt.Sprintf("%s %s:\n%s\n", specEmoji, styleEmoji, strings.Join(carParts, "\n"))
		}
		section += "\n"

		// Pagination check
		if currentMessage.Len()+len(section) > 1900 {
			pages = append(pages, currentMessage.String())
			currentMessage.Reset()
			currentMessage.WriteString(header)
		}
		currentMessage.WriteString(section)
	}

	if currentMessage.Len() > 0 {
		pages = append(pages, currentMessage.String())
	}
	return pages
}

func (s *OBPopularCarsSyncService) Sync(ctx context.Context) (string, error) {
	// Target channels: DB-configured (per server) with the env channel as fallback.
	targets := resolveFeedChannels(ctx, s.channelRepo, entity.OBChannelPopularCars, s.popularCarsCfg.ChannelID)
	if len(targets) == 0 {
		return "", fmt.Errorf("no channel configured for OB popular cars (use /idac set-channel online-battle-popular-cars or set DISCORD_OB_POPULAR_CARS_CHANNEL_ID)")
	}
	// The polling/freshness guard reads already-posted state from one reference
	// channel; pages are then reconciled to every target channel below.
	refChannel := targets[0]

	logger.Info(ctx, fmt.Sprintf("starting OB popular cars sync to %d channel(s)", len(targets)))

	var pages []string
	var err error
	maxPollingDuration := 14 * time.Minute
	pollingInterval := 1 * time.Minute
	startTime := time.Now()
	detectionTime := ""

	// 1. Fetch existing state from Discord
	lastReportedTimeStr := ""
	lastDetectedHeaderPrefix := "_Detected at: "

	botMessages, err := s.notifier.BotMessages(ctx, refChannel, 50)
	if err != nil {
		logger.Warn(ctx, fmt.Sprintf("could not fetch existing messages: %v", err))
		botMessages = nil
	}
	for _, m := range botMessages {
		if lastReportedTimeStr == "" && strings.Contains(m.Content, lastDetectedHeaderPrefix) {
			start := strings.Index(m.Content, lastDetectedHeaderPrefix) + len(lastDetectedHeaderPrefix)
			end := strings.Index(m.Content[start:], " (JST)")
			if end > -1 {
				lastReportedTimeStr = m.Content[start : start+end]
				logger.Info(ctx, fmt.Sprintf("found existing state in Discord, last reported: %s", lastReportedTimeStr))
			}
		}
	}

	// Polling Phase
	jstLoc := time.FixedZone("JST", 9*60*60)
	for {
		// Stop polling after the max duration regardless of the data state. This
		// MUST live at the top of the loop (not nested inside the "data found"
		// checks below): during a Sega outage the response has no "Calculated at:"
		// header, so a nested break would never fire and the loop would spin every
		// minute until ctx is cancelled.
		if time.Since(startTime) > maxPollingDuration {
			logger.Warn(ctx, "max polling duration reached, using latest available data")
			detectionTime = time.Now().In(jstLoc).Format("2006/01/02 15:04:05")
			break
		}

		// Get formatted pages (this also fetches from Sega internally)
		pages, err = s.GetOBPopularCarsPages(ctx, 1000, "all")
		if err != nil {
			return "", fmt.Errorf("failed to get popular cars pages: %w", err)
		}

		// Validation: check if data is fresh. Test the raw Index result for the
		// header before adding the prefix length — otherwise calcDateStart is 14
		// even when the header is absent, which both defeats the guard and risks a
		// slice-out-of-range on msg[calcDateStart:].
		if len(pages) > 0 {
			msg := pages[0]
			if headerIdx := strings.Index(msg, "Calculated at: "); headerIdx > -1 {
				calcDateStart := headerIdx + len("Calculated at: ")
				if calcDateEnd := strings.Index(msg[calcDateStart:], " (JST)"); calcDateEnd > -1 {
					calcDate := msg[calcDateStart : calcDateStart+calcDateEnd]

					// State-Aware Refresh Check
					isNewerThanDiscord := true
					if lastReportedTimeStr != "" {
						respTime, _ := time.ParseInLocation("2006/01/02 15:04:05", calcDate, jstLoc)
						discordTime, _ := time.ParseInLocation("2006/01/02 15:04:05", lastReportedTimeStr, jstLoc)
						isNewerThanDiscord = respTime.After(discordTime)
					}

					if s.obSyncService.IsDataFresh(calcDate) && isNewerThanDiscord {
						logger.Info(ctx, fmt.Sprintf("data is fresh & newer (calcDate: %s), proceeding", calcDate))
						detectionTime = time.Now().In(jstLoc).Format("2006/01/02 15:04:05")
						break
					}

					if !isNewerThanDiscord {
						logger.Info(ctx, fmt.Sprintf("data (%s) already reported in Discord, waiting", calcDate))
					} else {
						logger.Warn(ctx, fmt.Sprintf("sega is late (calcDate: %s), polling again", calcDate))
					}
				}
			}
		}

		select {
		case <-time.After(pollingInterval):
			// continue loop
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}

	// Reconcile every target channel to the freshly rendered pages. Each channel
	// is reconciled against its own current messages (edit / send / delete); the
	// reference channel reuses the messages already fetched above.
	for _, ch := range targets {
		existing := botMessages
		if ch != refChannel {
			existing, err = s.notifier.BotMessages(ctx, ch, 50)
			if err != nil {
				logger.Warn(ctx, fmt.Sprintf("could not fetch existing messages for %s: %v", ch, err))
				existing = nil
			}
		}
		if err := s.notifier.SyncPages(ctx, ch, existing, pages); err != nil {
			logger.Error(ctx, fmt.Sprintf("failed to sync popular cars pages to %s", ch), err)
		}
	}

	logger.Info(ctx, "OB popular cars sync completed")
	return detectionTime, nil
}
