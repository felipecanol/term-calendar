package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"term_calendar/internal/auth"
	"term_calendar/internal/calendar"
	"term_calendar/internal/config"
	"term_calendar/internal/ui"
)

func main() {
	setup := flag.Bool("setup", false, "re-run calendar selection (requires at least two calendars)")
	flag.Parse()

	if err := run(*setup); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", auth.FormatUserError(err))
		os.Exit(1)
	}
}

func run(forceSetup bool) error {
	paths, err := config.ResolvePaths()
	if err != nil {
		return err
	}
	if err := config.EnsureDir(); err != nil {
		return err
	}

	ctx := context.Background()
	hc, err := auth.Client(ctx, paths)
	if err != nil {
		return err
	}

	svc, err := calendar.NewService(ctx, hc)
	if err != nil {
		return err
	}

	appCfg, err := config.LoadAppConfig(paths.Config)
	if err != nil {
		return err
	}

	if forceSetup || !appCfg.HasCalendarSelection() {
		cals, err := svc.ListCalendars(ctx)
		if err != nil {
			return err
		}
		if len(cals) < 2 {
			return fmt.Errorf("your Google account has fewer than two calendars; at least two are required")
		}
		setupModel, err := ui.RunSetup(cals)
		if err != nil {
			return err
		}
		if setupModel.Canceled() {
			return fmt.Errorf("calendar setup canceled")
		}
		appCfg.CalendarIDs = setupModel.SelectedIDs()
		if err := config.SaveAppConfig(paths.Config, appCfg); err != nil {
			return err
		}
	}

	selected, err := resolveSelectedCalendars(ctx, svc, appCfg.CalendarIDs)
	if err != nil {
		return err
	}

	refresh := func() ([]calendar.Event, error) {
		return svc.FetchToday(context.Background(), selected, time.Now())
	}

	events, err := refresh()
	if err != nil {
		return err
	}

	model := ui.NewAgenda(events, refresh, appCfg.PollDuration())
	return ui.RunAgenda(model)
}

func resolveSelectedCalendars(ctx context.Context, svc *calendar.Service, ids []string) ([]calendar.CalendarMeta, error) {
	all, err := svc.ListCalendars(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]calendar.CalendarMeta, len(all))
	for _, c := range all {
		byID[c.ID] = c
	}
	var selected []calendar.CalendarMeta
	for _, id := range ids {
		c, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("configured calendar %q was not found; run with --setup", id)
		}
		selected = append(selected, c)
	}
	if len(selected) < 2 {
		return nil, fmt.Errorf("need at least two calendars; run with --setup")
	}
	return selected, nil
}
