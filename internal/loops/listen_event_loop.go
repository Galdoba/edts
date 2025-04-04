package loops

// func EventLoop(inboxex []string) {
// 	i := 0
// 	cooldown := 10.0
// 	fmt.Println("start")
// 	lastActionTime := time.Now().Add(-1 * time.Hour)
// 	for {
// 		i++
// 		fmt.Println("lap", i)
// 		if i > 100 {
// 			fmt.Println("stop")
// 			break
// 		}
// 		//COOLDOWN ACTION
// 		if time.Since(lastActionTime).Seconds() >= cooldown {
// 			fmt.Println("cooldown action")
// 			if err := cooldownAction(); err != nil {
// 				fmt.Println("cooldown action failed")
// 				continue
// 			}
// 			lastActionTime = time.Now()
// 		}
// 		//EXPLORE INBOX EVENTS
// 		time.Sleep(time.Second)
// 		for _, inbox := range inboxex {
// 			for _, ev := range listEvents(inbox) {
// 				fmt.Println("react to", events.Filename(ev))
// 				switch ev.Type() {
// 				case events.FILENAME_NORMALIZED:
// 					// e, err := structured.ReadFilenameNormalizedEvent(inbox + events.Filename(ev))
// 					// fmt.Println(e)
// 					// fmt.Println(err)
// 				}
// 				if err := reactTo(ev); err != nil {
// 					fmt.Println("failed to react:", err)
// 					continue
// 				}
// 				lastActionTime = time.Now()
// 				if err := os.Remove(inbox + events.Filename(ev)); err != nil {
// 					fmt.Println("failed to remove:", err)
// 					continue
// 				}
// 			}
// 		}
// 	}
// 	fmt.Println("end")
// }

// func listEvents(dir string) []events.Event {
// 	eventList := []events.Event{}
// 	fi, err := os.ReadDir(dir)
// 	if err != nil {
// 		fmt.Println(err)
// 		return nil
// 	}
// 	if len(fi) == 0 {
// 		return nil
// 	}
// 	for _, f := range fi {
// 		e, err := events.Assemble(dir + f.Name())
// 		if err != nil {
// 			fmt.Println("failed to read event", f.Name())
// 			continue
// 		}
// 		eventList = append(eventList, e)
// 	}
// 	return eventList
// }

// func reactTo(e events.Event) error {
// 	if e == nil {
// 		return fmt.Errorf("not event")
// 	}
// 	//do smthng
// 	fmt.Println("this is reaction")
// 	return nil
// }

// func cooldownAction() error {
// 	fmt.Println("this is colldown action")
// 	return nil
// }
