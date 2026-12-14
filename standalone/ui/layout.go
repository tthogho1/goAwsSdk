package ui

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"ec2viewer/model"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/atotto/clipboard"
)

// LayoutTopBar draws the view tabs, the profile menu and the buttons of the
// active view ("Fetch"/"Execute"/... for EC2, "Refresh" for Batch)
func LayoutTopBar(gtx layout.Context, th *material.Theme, s *AppState) layout.Dimensions {
	// Toggle the profile menu open/closed when the profile button is clicked
	for s.ProfileMenuBtn.Clicked(gtx) {
		s.ProfileMenuOpen = !s.ProfileMenuOpen
	}
	// Handle profile selection from the menu
	for i := range s.ProfileMenuItems {
		for s.ProfileMenuItems[i].Clicked(gtx) {
			if i < len(s.Profiles) {
				s.SelectedProfile = s.Profiles[i]
			}
			s.ProfileMenuOpen = false
		}
	}

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				children := []layout.FlexChild{
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return tabButton(gtx, th, &s.TabEC2Btn, "EC2", s.ActiveTab == TabEC2)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return tabButton(gtx, th, &s.TabBatchBtn, "Batch", s.ActiveTab == TabBatch)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return tabButton(gtx, th, &s.TabSubnetBtn, "Subnets", s.ActiveTab == TabSubnet)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return tabButton(gtx, th, &s.TabS3Btn, "S3", s.ActiveTab == TabS3)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(16)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						lbl := material.Body1(th, "Profile: ")
						return lbl.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return s.ProfileMenuBtn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							text := s.SelectedProfile
							if text == "" {
								text = "(select profile)"
							}
							lbl := material.Body1(th, text+" v")
							return layout.UniformInset(unit.Dp(6)).Layout(gtx, lbl.Layout)
						})
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Dimensions{Size: image.Point{X: gtx.Constraints.Max.X, Y: gtx.Constraints.Min.Y}}
					}),
				}
				if s.ActiveTab == TabBatch || s.ActiveTab == TabSubnet || s.ActiveTab == TabS3 {
					// filterBox draws a labelled single-line editor that submits on Enter
					filterBox := func(label string, ed *widget.Editor, hint string) {
						children = append(children,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return material.Body1(th, label).Layout(gtx)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min.X = gtx.Dp(unit.Dp(200))
								gtx.Constraints.Max.X = gtx.Dp(unit.Dp(200))
								ed.SingleLine = true
								ed.Submit = true
								e := material.Editor(th, ed, hint)
								return widget.Border{
									Color: color.NRGBA{R: 180, G: 180, B: 180, A: 255}, Width: unit.Dp(1), CornerRadius: unit.Dp(2),
								}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return layout.UniformInset(unit.Dp(4)).Layout(gtx, e.Layout)
								})
							}),
						)
					}
					refreshBtn := &s.BatchRefreshBtn
					switch s.ActiveTab {
					case TabSubnet:
						refreshBtn = &s.SubnetRefreshBtn
						filterBox("VPC: ", &s.SubnetVpcEd, "vpc-... (empty = all)")
					case TabS3:
						refreshBtn = &s.S3RefreshBtn
						filterBox("Prefix: ", &s.S3PrefixEd, "key prefix + Enter")
					}
					children = append(children,
						layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							btn := material.Button(th, refreshBtn, "Refresh")
							btn.Inset = layout.UniformInset(unit.Dp(6))
							return btn.Layout(gtx)
						}),
					)
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx, children...)
				}
				children = append(children,
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						btn := material.Button(th, &s.FetchBtn, "Fetch")
						btn.Inset = layout.UniformInset(unit.Dp(6))
						return btn.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						btn := material.Button(th, &s.ExecuteBtn, "Execute")
						btn.Inset = layout.UniformInset(unit.Dp(6))
						if !s.HasStatusChanges() {
							btn.Background = color.NRGBA{R: 180, G: 180, B: 180, A: 255}
						}
						return btn.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						btn := material.Button(th, &s.CostBtn, "Cost")
						btn.Inset = layout.UniformInset(unit.Dp(6))
						return btn.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(16)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						cb := material.CheckBox(th, &s.CfnRelated, "with VPC/Subnet/SG")
						return cb.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						label := "Generate CFn"
						if s.CfnRunning {
							label = "Generating..."
						}
						btn := material.Button(th, &s.CfnBtn, label)
						btn.Inset = layout.UniformInset(unit.Dp(6))
						if s.CfnRunning || len(s.SelectedInstanceIDs()) == 0 {
							btn.Background = color.NRGBA{R: 180, G: 180, B: 180, A: 255}
						}
						return btn.Layout(gtx)
					}),
				)
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx, children...)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !s.ProfileMenuOpen {
				return layout.Dimensions{}
			}
			return drawRowBackground(gtx, color.NRGBA{R: 245, G: 245, B: 245, A: 255}, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					var children []layout.FlexChild
					for i, p := range s.Profiles {
						idx := i
						name := p
						children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return s.ProfileMenuItems[idx].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								lbl := material.Body2(th, name)
								if name == s.SelectedProfile {
									lbl.Color = color.NRGBA{R: 0, G: 80, B: 160, A: 255}
									lbl.Font.Weight = font.Bold
								}
								lbl.MaxLines = 1
								return layout.UniformInset(unit.Dp(4)).Layout(gtx, lbl.Layout)
							})
						}))
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
				})
			})
		}),
	)
}

// LayoutMessage draws an error or informational message
func LayoutMessage(gtx layout.Context, th *material.Theme, msg string, col color.NRGBA) layout.Dimensions {
	return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		lbl := material.Body2(th, msg)
		lbl.Color = col
		return lbl.Layout(gtx)
	})
}

// LayoutSearchBar draws the search field for filtering by instance name
func LayoutSearchBar(gtx layout.Context, th *material.Theme, s *AppState) layout.Dimensions {
	return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				s.SearchEditor.SingleLine = true
				ed := material.Editor(th, &s.SearchEditor, "Filter by name")
				return ed.Layout(gtx)
			}),
		)
	})
}

// LayoutTable draws the instance information in a table format
func LayoutTable(gtx layout.Context, th *material.Theme, s *AppState) layout.Dimensions {
	s.EnsureColVisible()

	// Handle clicks on the on/off toggle buttons
	for i := range s.ToggleBtns {
		for s.ToggleBtns[i].Clicked(gtx) {
			if i < len(s.DesiredStatus) && i < len(s.OriginalStatus) && s.OriginalStatus[i] != "-" {
				if s.DesiredStatus[i] == "on" {
					s.DesiredStatus[i] = "off"
				} else {
					s.DesiredStatus[i] = "on"
				}
				s.logDebugf("Toggle clicked for instance %d -> desiredStatus: %s", i, s.DesiredStatus[i])
			}
		}
	}

	// Handle cell clicks (copy to clipboard)
	cols := len(Headers)
	for i := range s.CellClickables {
		for s.CellClickables[i].Clicked(gtx) {
			instIdx := i / cols
			colIdx := i % cols
			if instIdx < 0 || instIdx >= len(s.Instances) {
				continue
			}
			var txt string
			inst := s.Instances[instIdx]
			switch colIdx {
			case 0:
				txt = inst.ID
				if s.OnRowDetail != nil {
					s.OnRowDetail(inst.ID)
				}
			case 1:
				txt = inst.Status
			case 2:
				txt = inst.InstanceType
			case 3:
				txt = inst.DisplayPrivateIP()
			case 4:
				txt = inst.PublicIP
			case 5:
				txt = inst.Name
			case 6:
				if instIdx < len(s.DesiredStatus) {
					txt = s.DesiredStatus[instIdx]
				} else {
					txt = ""
				}
			default:
				txt = ""
			}
			if txt == "" {
				s.ErrMsg = "Nothing to copy"
				s.InfoMsg = ""
				continue
			}
			if err := clipboard.WriteAll(txt); err != nil {
				s.ErrMsg = "Failed to copy to clipboard: " + err.Error()
				s.InfoMsg = ""
			} else {
				s.InfoMsg = "Copied: " + txt
				s.ErrMsg = ""
			}
		}
	}

	// Toggle the menu open/closed when the header status button is clicked
	for s.HeaderStatusBtn.Clicked(gtx) {
		s.HeaderStatusMenuOpen = !s.HeaderStatusMenuOpen
		s.logDebugf("headerStatusBtn clicked; menu open: %t", s.HeaderStatusMenuOpen)
	}

	// Toggle the column visibility menu open/closed when clicked
	for s.ColMenuBtn.Clicked(gtx) {
		s.ColMenuOpen = !s.ColMenuOpen
	}
	// Toggle column visibility when a column-visibility menu item is clicked (the ID column is excluded since it's required)
	for i := range s.ColMenuItems {
		for s.ColMenuItems[i].Clicked(gtx) {
			if i == 0 {
				continue
			}
			s.ColVisible[i] = !s.ColVisible[i]
		}
	}

	// Recompute visible indices if necessary
	if s.VisibleDirty {
		s.VisibleIndices = s.VisibleIndices[:0]
		for i := range s.Instances {
			match := false
			if s.HeaderStatusFilter == "" {
				match = true
			} else {
				switch s.HeaderStatusFilter {
				case "running":
					match = s.Instances[i].Status == "running"
				case "stopped":
					match = s.Instances[i].Status == "stopped"
				case "other":
					match = model.MapStatus(s.Instances[i].Status) == "-"
				}
			}
			// Apply the name search filter
			if match && s.SearchQuery != "" {
				name := strings.ToLower(s.Instances[i].Name)
				if !strings.Contains(name, strings.ToLower(s.SearchQuery)) {
					match = false
				}
			}
			if match {
				s.VisibleIndices = append(s.VisibleIndices, i)
			}
		}
		s.VisibleDirty = false
		s.logDebugf("Recomputed visibleIndices; filter=%s count=%d menuOpen=%t", s.HeaderStatusFilter, len(s.VisibleIndices), s.HeaderStatusMenuOpen)
	}

	// Flex children: header + optional menu + data rows
	var flexChildren []layout.FlexChild

	// Header row
	flexChildren = append(flexChildren, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return drawRowBackground(gtx, color.NRGBA{R: 220, G: 220, B: 240, A: 255}, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				var children []layout.FlexChild
				for i, h := range Headers {
					if !s.ColVisible[i] {
						continue
					}
					colW := ColWidths[i]
					idx := i
					children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Dp(colW)
						gtx.Constraints.Max.X = gtx.Dp(colW)
						if idx == 1 {
							display := "Status"
							if s.HeaderStatusFilter != "" {
								display = display + " (" + s.HeaderStatusFilter + ")"
							}
							return s.HeaderStatusBtn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								lbl := material.Body2(th, display)
								lbl.Font.Weight = font.Bold
								if s.HeaderStatusFilter != "" {
									lbl.Color = color.NRGBA{R: 0, G: 80, B: 160, A: 255}
								}
								lbl.MaxLines = 1
								return lbl.Layout(gtx)
							})
						}
						lbl := material.Body2(th, h)
						lbl.Font.Weight = font.Bold
						lbl.MaxLines = 1
						return lbl.Layout(gtx)
					}))
				}
				children = append(children, layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout))
				children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return s.ColMenuBtn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						// Use ASCII only (symbols like ▾ inflate row height via fallback font)
						lbl := material.Body2(th, "Columns v")
						lbl.Font.Weight = font.Bold
						lbl.MaxLines = 1
						return lbl.Layout(gtx)
					})
				}))
				return layout.Flex{}.Layout(gtx, children...)
			})
		})
	}))

	// Column visibility toggle menu
	if s.ColMenuOpen {
		flexChildren = append(flexChildren, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return drawRowBackground(gtx, color.NRGBA{R: 245, G: 245, B: 245, A: 255}, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					var children []layout.FlexChild
					for i, h := range Headers {
						idx := i
						label := h
						children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return s.ColMenuItems[idx].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								mark := "[ ] "
								if s.ColVisible[idx] {
									mark = "[x] "
								}
								lbl := material.Body2(th, mark+label)
								lbl.MaxLines = 1
								if idx == 0 {
									lbl.Color = color.NRGBA{R: 150, G: 150, B: 150, A: 255}
								}
								return lbl.Layout(gtx)
							})
						}))
						children = append(children, layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout))
					}
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx, children...)
				})
			})
		}))
	}

	// Selector menu (outside the list)
	if s.HeaderStatusMenuOpen {
		flexChildren = append(flexChildren, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return drawRowBackground(gtx, color.NRGBA{R: 245, G: 245, B: 245, A: 255}, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					s.logDebug("Rendering selector row (outside list)")
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							s.logDebug("Render menu button: All")
							return s.HeaderMenuAll.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								lbl := material.Body2(th, "All")
								if s.HeaderStatusFilter == "" {
									lbl.Color = color.NRGBA{R: 0, G: 80, B: 160, A: 255}
								}
								return lbl.Layout(gtx)
							})
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							s.logDebug("Render menu button: Running")
							return s.HeaderMenuRunning.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								lbl := material.Body2(th, "Running")
								if s.HeaderStatusFilter == "running" {
									lbl.Color = color.NRGBA{R: 0, G: 80, B: 160, A: 255}
								}
								return lbl.Layout(gtx)
							})
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							s.logDebug("Render menu button: Stopped")
							return s.HeaderMenuStopped.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								lbl := material.Body2(th, "Stopped")
								if s.HeaderStatusFilter == "stopped" {
									lbl.Color = color.NRGBA{R: 0, G: 80, B: 160, A: 255}
								}
								return lbl.Layout(gtx)
							})
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							s.logDebug("Render menu button: Other")
							return s.HeaderMenuOther.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								lbl := material.Body2(th, "Other")
								if s.HeaderStatusFilter == "other" {
									lbl.Color = color.NRGBA{R: 0, G: 80, B: 160, A: 255}
								}
								return lbl.Layout(gtx)
							})
						}),
					)
				})
			})
		}))

		// Handle menu button clicks
		for s.HeaderMenuAll.Clicked(gtx) {
			s.HeaderStatusFilter = ""
			s.HeaderStatusMenuOpen = false
			s.VisibleDirty = true
			s.logDebug("Header menu: All selected")
		}
		for s.HeaderMenuRunning.Clicked(gtx) {
			s.HeaderStatusFilter = "running"
			s.HeaderStatusMenuOpen = false
			s.VisibleDirty = true
			s.logDebug("Header menu: Running selected")
		}
		for s.HeaderMenuStopped.Clicked(gtx) {
			s.HeaderStatusFilter = "stopped"
			s.HeaderStatusMenuOpen = false
			s.VisibleDirty = true
			s.logDebug("Header menu: Stopped selected")
		}
		for s.HeaderMenuOther.Clicked(gtx) {
			s.HeaderStatusFilter = "other"
			s.HeaderStatusMenuOpen = false
			s.VisibleDirty = true
			s.logDebug("Header menu: Other selected")
		}
	}

	// Data rows
	flexChildren = append(flexChildren, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
		return material.List(th, &s.TableList).Layout(gtx, len(s.VisibleIndices), func(gtx layout.Context, idx int) layout.Dimensions {
			actualIdx := s.VisibleIndices[idx]
			// Zebra-stripe background
			bg := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
			if idx%2 == 0 {
				bg = color.NRGBA{R: 245, G: 245, B: 245, A: 255}
			}
			return drawRowBackground(gtx, bg, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					inst := s.Instances[actualIdx]
					statusDisplay := "-"
					if actualIdx < len(s.DesiredStatus) {
						statusDisplay = s.DesiredStatus[actualIdx]
						if s.DesiredStatus[actualIdx] != s.OriginalStatus[actualIdx] {
							statusDisplay += "*"
						}
					}
					cells := []string{inst.ID, inst.Status, inst.InstanceType, inst.DisplayPrivateIP(), inst.PublicIP, inst.Name, statusDisplay, ""}
					var children []layout.FlexChild
					for i, cell := range cells {
						if !s.ColVisible[i] {
							continue
						}
						cellText := cell
						colW := ColWidths[i]
						cellIdx := i
						children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Dp(colW)
							gtx.Constraints.Max.X = gtx.Dp(colW)
							// Select column: checkbox for CFn generation
							if cellIdx == SelectCol && actualIdx < len(s.SelectBoxes) {
								return material.CheckBox(th, &s.SelectBoxes[actualIdx], "").Layout(gtx)
							}
							clickIdx := actualIdx*len(cells) + cellIdx
							if clickIdx < 0 || clickIdx >= len(s.CellClickables) {
								lbl := material.Body2(th, cellText)
								lbl.MaxLines = 1
								return lbl.Layout(gtx)
							}
							// Final column: toggle + copy
							if cellIdx == 6 && actualIdx < len(s.ToggleBtns) {
								return s.CellClickables[clickIdx].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return s.ToggleBtns[actualIdx].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										lbl := material.Body2(th, cellText)
										lbl.Font.Weight = font.Bold
										switch {
										case strings.HasPrefix(cellText, "on"):
											lbl.Color = color.NRGBA{R: 0, G: 160, B: 0, A: 255}
										case strings.HasPrefix(cellText, "off"):
											lbl.Color = color.NRGBA{R: 220, G: 50, B: 50, A: 255}
										default:
											lbl.Color = color.NRGBA{R: 150, G: 150, B: 150, A: 255}
										}
										lbl.MaxLines = 1
										return lbl.Layout(gtx)
									})
								})
							}
							// Other columns: wrap with a clickable for copying
							return s.CellClickables[clickIdx].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								lbl := material.Body2(th, cellText)
								lbl.MaxLines = 1
								return lbl.Layout(gtx)
							})
						}))
					}
					return layout.Flex{}.Layout(gtx, children...)
				})
			})
		})
	}))

	// Center the table horizontally (hidden columns are excluded from the width calculation)
	tableWidth := 0
	for i, w := range ColWidths {
		if !s.ColVisible[i] {
			continue
		}
		tableWidth += gtx.Dp(w)
	}
	tableWidth += 2 * gtx.Dp(unit.Dp(4)) // UniformInset(4) left + right

	availW := gtx.Constraints.Max.X
	if availW > tableWidth {
		leftPx := (availW - tableWidth) / 2
		macro := op.Record(gtx.Ops)
		gtx.Constraints.Max.X = tableWidth
		gtx.Constraints.Min.X = tableWidth
		dims := layout.Flex{Axis: layout.Vertical}.Layout(gtx, flexChildren...)
		call := macro.Stop()
		stack := op.Offset(image.Point{X: leftPx}).Push(gtx.Ops)
		call.Add(gtx.Ops)
		stack.Pop()
		dims.Size.X = availW
		return dims
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, flexChildren...)
}

// LayoutFooter draws the footer showing the instance count and hints
func LayoutFooter(gtx layout.Context, th *material.Theme, s *AppState) layout.Dimensions {
	return drawRowBackground(gtx, color.NRGBA{R: 220, G: 220, B: 240, A: 255}, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(unit.Dp(6)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			total := len(s.Instances)
			visible := len(s.VisibleIndices)
			countText := fmt.Sprintf("Showing: %d / %d total", visible, total)
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					lbl := material.Body2(th, countText)
					return lbl.Layout(gtx)
				}),
				layout.Flexed(1, layout.Spacer{}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					lbl := material.Body2(th, "Click a cell to copy to clipboard")
					lbl.Color = color.NRGBA{R: 100, G: 100, B: 100, A: 255}
					return lbl.Layout(gtx)
				}),
			)
		})
	})
}

// LayoutCostPopup draws the per-service AWS cost as a modal popup centered
// over the whole window. A dimmed backdrop blocks clicks to the view below;
// clicking the backdrop or the Close button dismisses it.
func LayoutCostPopup(gtx layout.Context, th *material.Theme, s *AppState) layout.Dimensions {
	if !s.CostPanelOpen {
		return layout.Dimensions{}
	}
	if s.CostCloseBtn.Clicked(gtx) || s.CostScrim.Clicked(gtx) {
		s.CostPanelOpen = false
		return layout.Dimensions{}
	}
	s.CostCard.Clicked(gtx) // drain: clicks on the card body do nothing
	s.CostList.Axis = layout.Vertical

	full := gtx.Constraints.Max
	gtx.Constraints.Min = full
	return layout.Stack{}.Layout(gtx,
		// Backdrop: dims the window and captures pointer input
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			return s.CostScrim.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				sz := gtx.Constraints.Min
				paint.FillShape(gtx.Ops, color.NRGBA{A: 110}, clip.Rect{Max: sz}.Op())
				return layout.Dimensions{Size: sz}
			})
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				w := gtx.Dp(unit.Dp(520))
				if w > full.X-gtx.Dp(unit.Dp(32)) {
					w = full.X - gtx.Dp(unit.Dp(32))
				}
				h := full.Y * 3 / 4
				gtx.Constraints = layout.Exact(image.Pt(w, h))
				return s.CostCard.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layoutCostCard(gtx, th, s)
				})
			})
		}),
	)
}

// layoutCostCard draws the popup card: title + Close, scrollable service list, total
func layoutCostCard(gtx layout.Context, th *material.Theme, s *AppState) layout.Dimensions {
	sz := gtx.Constraints.Min
	r := gtx.Dp(unit.Dp(8))
	paint.FillShape(gtx.Ops, color.NRGBA{R: 250, G: 250, B: 235, A: 255},
		clip.UniformRRect(image.Rectangle{Max: sz}, r).Op(gtx.Ops))

	return layout.UniformInset(unit.Dp(12)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						title := "AWS Cost"
						if s.CostPeriod != "" {
							title = title + " (" + s.CostPeriod + ")"
						}
						lbl := material.H6(th, title)
						lbl.MaxLines = 1
						return lbl.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						btn := material.Button(th, &s.CostCloseBtn, "Close")
						btn.Inset = layout.UniformInset(unit.Dp(6))
						return btn.Layout(gtx)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if len(s.CostEntries) == 0 {
					return material.Body2(th, "No cost data for this period").Layout(gtx)
				}
				return material.List(th, &s.CostList).Layout(gtx, len(s.CostEntries), func(gtx layout.Context, i int) layout.Dimensions {
					entry := s.CostEntries[i]
					return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(2), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								lbl := material.Body2(th, entry.Service)
								lbl.MaxLines = 1
								return lbl.Layout(gtx)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								lbl := material.Body2(th, "$"+entry.Amount)
								lbl.MaxLines = 1
								return lbl.Layout(gtx)
							}),
						)
					})
				})
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				lbl := material.Body1(th, fmt.Sprintf("Total: $%.2f", s.CostTotal))
				lbl.Font.Weight = font.Bold
				return lbl.Layout(gtx)
			}),
		)
	})
}

// LayoutDetailPanel draws a panel showing VPC/Subnet/SecurityGroup/Tag
// details for the instance selected via OnRowDetail (ID cell click).
func LayoutDetailPanel(gtx layout.Context, th *material.Theme, s *AppState) layout.Dimensions {
	if !s.DetailPanelOpen {
		return layout.Dimensions{}
	}
	for s.DetailCloseBtn.Clicked(gtx) {
		s.DetailPanelOpen = false
	}
	return drawRowBackground(gtx, color.NRGBA{R: 235, G: 245, B: 250, A: 255}, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			var children []layout.FlexChild

			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						title := "Instance Detail"
						if s.Detail.InstanceId != "" {
							title = title + ": " + s.Detail.InstanceId
						}
						lbl := material.Body1(th, title)
						lbl.Font.Weight = font.Bold
						return lbl.Layout(gtx)
					}),
					layout.Flexed(1, layout.Spacer{}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if s.Detail.InstanceId == "" || s.DetailErr != "" {
							return layout.Dimensions{}
						}
						btn := material.Button(th, &s.SGEditBtn, "Edit SGs")
						btn.Inset = layout.UniformInset(unit.Dp(4))
						return layout.Inset{Right: unit.Dp(8)}.Layout(gtx, btn.Layout)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						btn := material.Button(th, &s.DetailCloseBtn, "Close")
						btn.Inset = layout.UniformInset(unit.Dp(4))
						return btn.Layout(gtx)
					}),
				)
			}))

			if s.DetailErr != "" {
				errText := s.DetailErr
				children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					lbl := material.Body2(th, errText)
					lbl.Color = color.NRGBA{R: 220, G: 50, B: 50, A: 255}
					return lbl.Layout(gtx)
				}))
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
			}

			addRow := func(label, value string) {
				children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Dp(unit.Dp(120))
							lbl := material.Body2(th, label)
							lbl.Font.Weight = font.Bold
							lbl.MaxLines = 1
							return lbl.Layout(gtx)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							lbl := material.Body2(th, value)
							lbl.MaxLines = 1
							return lbl.Layout(gtx)
						}),
					)
				}))
			}

			addRow("VPC:", s.Detail.VpcId)
			addRow("Subnet:", s.Detail.SubnetId)

			if len(s.Detail.SecurityGroups) == 0 {
				addRow("Security Groups:", "(none)")
			} else {
				for i, sg := range s.Detail.SecurityGroups {
					label := "Security Groups:"
					if i > 0 {
						label = ""
					}
					addRow(label, sg)
				}
			}

			if len(s.Detail.Tags) == 0 {
				addRow("Tags:", "(none)")
			} else {
				for i, tag := range s.Detail.Tags {
					label := "Tags:"
					if i > 0 {
						label = ""
					}
					addRow(label, tag.Key+" = "+tag.Value)
				}
			}

			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		})
	})
}

// cfnMaxWarnings is the number of generator warnings listed in the CFn panel
const cfnMaxWarnings = 5

// LayoutCfnPanel draws a panel with the generated CloudFormation template:
// the included resources, generator warnings and a read-only YAML preview.
func LayoutCfnPanel(gtx layout.Context, th *material.Theme, s *AppState) layout.Dimensions {
	if !s.CfnPanelOpen {
		return layout.Dimensions{}
	}
	for s.CfnCloseBtn.Clicked(gtx) {
		s.CfnPanelOpen = false
	}
	return drawRowBackground(gtx, color.NRGBA{R: 240, G: 250, B: 240, A: 255}, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			var children []layout.FlexChild

			button := func(c *widget.Clickable, text string) layout.FlexChild {
				return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					btn := material.Button(th, c, text)
					btn.Inset = layout.UniformInset(unit.Dp(4))
					return layout.Inset{Left: unit.Dp(8)}.Layout(gtx, btn.Layout)
				})
			}
			header := []layout.FlexChild{
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					lbl := material.Body1(th, fmt.Sprintf("CloudFormation Template (%d resources)", len(s.Cfn.Resources)))
					lbl.Font.Weight = font.Bold
					return lbl.Layout(gtx)
				}),
				layout.Flexed(1, layout.Spacer{}.Layout),
			}
			if s.Cfn.Template != "" {
				header = append(header, button(&s.CfnCopyBtn, "Copy"), button(&s.CfnSaveBtn, "Save"))
			}
			header = append(header, button(&s.CfnCloseBtn, "Close"))
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx, header...)
			}))

			addLine := func(text string, col color.NRGBA, maxLines int) {
				children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					lbl := material.Body2(th, text)
					lbl.Color = col
					lbl.MaxLines = maxLines
					return lbl.Layout(gtx)
				}))
			}
			gray := color.NRGBA{R: 90, G: 90, B: 90, A: 255}
			if len(s.Cfn.Resources) > 0 {
				addLine("Resources: "+strings.Join(s.Cfn.Resources, ", "), gray, 2)
			}
			if s.Cfn.Err != "" {
				addLine(s.Cfn.Err, color.NRGBA{R: 220, G: 50, B: 50, A: 255}, 6)
			}
			warn := color.NRGBA{R: 180, G: 110, B: 0, A: 255}
			for i, w := range s.Cfn.Warnings {
				if i == cfnMaxWarnings {
					addLine(fmt.Sprintf("... and %d more warnings", len(s.Cfn.Warnings)-cfnMaxWarnings), warn, 1)
					break
				}
				addLine("Warning: "+w, warn, 1)
			}

			if s.Cfn.Template != "" {
				addLine("Draft only: review IAM, security group rules and hardcoded IDs, and validate before deploying.", gray, 1)
				children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					s.CfnEditor.ReadOnly = true
					h := gtx.Dp(unit.Dp(220))
					gtx.Constraints.Min.Y = h
					gtx.Constraints.Max.Y = h
					return drawRowBackground(gtx, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							ed := material.Editor(th, &s.CfnEditor, "")
							ed.TextSize = unit.Sp(12)
							return ed.Layout(gtx)
						})
					})
				}))
			}

			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		})
	})
}

// sgRuleColWidths are the widths of the rule table columns:
// direction, protocol, ports, source, description, button
var sgRuleColWidths = []unit.Dp{70, 60, 100, 170, 260, 90}

// sgDisplayProto shows protocol "-1" as "all"
func sgDisplayProto(p string) string {
	if p == "-1" {
		return "all"
	}
	return p
}

// sgDisplayPorts formats a rule's port range for display
func sgDisplayPorts(r model.SGRule) string {
	if r.Protocol == "-1" || (r.FromPort == "-1" && r.ToPort == "-1") {
		return "all"
	}
	if r.Protocol == "icmp" {
		return "type " + r.FromPort + " code " + r.ToPort
	}
	if r.FromPort == r.ToPort {
		return r.FromPort
	}
	return r.FromPort + "-" + r.ToPort
}

// LayoutSGPanel draws the security group editor for one instance: which SGs
// are attached, the rules of the selected SG, and a form to add a rule.
// Button clicks are handled by the event loop in main.go.
func LayoutSGPanel(gtx layout.Context, th *material.Theme, s *AppState) layout.Dimensions {
	if !s.SGPanelOpen {
		return layout.Dimensions{}
	}
	for s.SGCloseBtn.Clicked(gtx) {
		s.SGPanelOpen = false
	}
	blue := color.NRGBA{R: 0, G: 80, B: 160, A: 255}
	gray := color.NRGBA{R: 130, G: 130, B: 130, A: 255}

	button := func(c *widget.Clickable, text string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			btn := material.Button(th, c, text)
			btn.Inset = layout.UniformInset(unit.Dp(4))
			return btn.Layout(gtx)
		}
	}
	label := func(text string, bold bool) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			lbl := material.Body2(th, text)
			if bold {
				lbl.Font.Weight = font.Bold
			}
			lbl.MaxLines = 1
			return lbl.Layout(gtx)
		}
	}
	editor := func(ed *widget.Editor, hint string, w unit.Dp) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			ed.SingleLine = true
			gtx.Constraints.Min.X = gtx.Dp(w)
			gtx.Constraints.Max.X = gtx.Dp(w)
			return drawRowBackground(gtx, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(4)).Layout(gtx, material.Editor(th, ed, hint).Layout)
			})
		}
	}
	space := layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout)
	row := func(children ...layout.FlexChild) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx, children...)
			})
		})
	}

	return drawRowBackground(gtx, color.NRGBA{R: 250, G: 240, B: 235, A: 255}, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			var children []layout.FlexChild

			// Header
			title := "Security Groups: " + s.SGInstanceID
			if s.SGVpcID != "" {
				title += " (" + s.SGVpcID + ")"
			}
			children = append(children, row(
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					lbl := material.Body1(th, title)
					lbl.Font.Weight = font.Bold
					return lbl.Layout(gtx)
				}),
				layout.Flexed(1, layout.Spacer{}.Layout),
				layout.Rigid(button(&s.SGCloseBtn, "Close")),
			))

			// Attached SGs: checkbox per SG in the VPC + Apply
			children = append(children, row(
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Dp(unit.Dp(80))
					return label("Attached:", true)(gtx)
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					if len(s.SGAll) == 0 {
						return label("(no security groups found in this VPC)", false)(gtx)
					}
					s.SGAttachList.Axis = layout.Horizontal
					return material.List(th, &s.SGAttachList).Layout(gtx, len(s.SGAll), func(gtx layout.Context, i int) layout.Dimensions {
						if i >= len(s.SGAttachBoxes) {
							return layout.Dimensions{}
						}
						return layout.Inset{Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(material.CheckBox(th, &s.SGAttachBoxes[i], s.SGAll[i].Label()).Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									if !s.SGCanDelete(i) || i >= len(s.SGGroupDelBtns) {
										return layout.Dimensions{}
									}
									pending := s.SGGroupDelPending == s.SGAll[i].ID
									txt := "Delete"
									if pending {
										txt = "Confirm?"
									}
									btn := material.Button(th, &s.SGGroupDelBtns[i], txt)
									btn.Inset = layout.UniformInset(unit.Dp(2))
									btn.TextSize = unit.Sp(12)
									if pending {
										btn.Background = color.NRGBA{R: 220, G: 50, B: 50, A: 255}
									}
									return layout.Inset{Left: unit.Dp(4)}.Layout(gtx, btn.Layout)
								}),
							)
						})
					})
				}),
				space,
				layout.Rigid(button(&s.SGApplyBtn, "Apply")),
			))

			// Which attached SG's rules to show
			sel := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Dp(unit.Dp(80))
				return label("Rules for:", true)(gtx)
			})}
			if len(s.SGAttached) == 0 {
				sel = append(sel, layout.Rigid(label("(no attached security groups)", false)))
			}
			for i, id := range s.SGAttached {
				if i >= len(s.SGSelectBtns) {
					break
				}
				idx, gid := i, id
				sel = append(sel, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return s.SGSelectBtns[idx].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						lbl := material.Body2(th, gid)
						if gid == s.SGSelected {
							lbl.Color = blue
							lbl.Font.Weight = font.Bold
						}
						lbl.MaxLines = 1
						return layout.UniformInset(unit.Dp(4)).Layout(gtx, lbl.Layout)
					})
				}), space)
			}
			children = append(children, row(sel...))

			// Rule table
			cell := func(i int, w layout.Widget) layout.FlexChild {
				return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Dp(sgRuleColWidths[i])
					gtx.Constraints.Max.X = gtx.Dp(sgRuleColWidths[i])
					return w(gtx)
				})
			}
			children = append(children, row(
				cell(0, label("Dir", true)), cell(1, label("Proto", true)), cell(2, label("Ports", true)),
				cell(3, label("Source", true)), cell(4, label("Description", true)),
			))
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				h := gtx.Dp(unit.Dp(130))
				gtx.Constraints.Min.Y = h
				gtx.Constraints.Max.Y = h
				return drawRowBackground(gtx, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, func(gtx layout.Context) layout.Dimensions {
					if s.SGSelected != "" && len(s.SGRules) == 0 {
						return layout.UniformInset(unit.Dp(4)).Layout(gtx, label("(no rules)", false))
					}
					s.SGRuleList.Axis = layout.Vertical
					return material.List(th, &s.SGRuleList).Layout(gtx, len(s.SGRules), func(gtx layout.Context, i int) layout.Dimensions {
						r := s.SGRules[i]
						text := func(t string) layout.Widget {
							return func(gtx layout.Context) layout.Dimensions {
								lbl := material.Body2(th, t)
								lbl.MaxLines = 1
								if !r.Editable {
									lbl.Color = gray
								}
								return lbl.Layout(gtx)
							}
						}
						action := func(gtx layout.Context) layout.Dimensions {
							if !r.Editable {
								return text("read-only")(gtx)
							}
							if i >= len(s.SGRuleDelBtns) {
								return layout.Dimensions{}
							}
							txt := "Delete"
							if s.SGDelPending == i {
								txt = "Confirm?"
							}
							btn := material.Button(th, &s.SGRuleDelBtns[i], txt)
							btn.Inset = layout.UniformInset(unit.Dp(2))
							btn.TextSize = unit.Sp(12)
							if s.SGDelPending == i {
								btn.Background = color.NRGBA{R: 220, G: 50, B: 50, A: 255}
							}
							return btn.Layout(gtx)
						}
						return layout.UniformInset(unit.Dp(2)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								cell(0, text(r.Direction)), cell(1, text(sgDisplayProto(r.Protocol))),
								cell(2, text(sgDisplayPorts(r))), cell(3, text(r.Cidr)),
								cell(4, text(r.Description)), cell(5, action),
							)
						})
					})
				})
			}))

			// Add-rule form
			children = append(children, row(
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Dp(unit.Dp(80))
					return label("Add rule:", true)(gtx)
				}),
				layout.Rigid(button(&s.SGDirBtn, s.SGNewDir)), space,
				layout.Rigid(button(&s.SGProtoBtn, s.SGNewProto)), space,
				layout.Rigid(editor(&s.SGFromEd, "From", 70)), space,
				layout.Rigid(editor(&s.SGToEd, "To", 70)), space,
				layout.Rigid(editor(&s.SGCidrEd, "CIDR e.g. 203.0.113.5/32", 210)), space,
				layout.Rigid(editor(&s.SGDescEd, "Description", 180)), space,
				layout.Rigid(button(&s.SGAddBtn, "Add")),
			))

			// Create a new security group in this VPC
			children = append(children, row(
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Dp(unit.Dp(80))
					return label("New SG:", true)(gtx)
				}),
				layout.Rigid(editor(&s.SGNewNameEd, "Name", 180)), space,
				layout.Rigid(editor(&s.SGNewGroupDesc, "Description (default: name)", 260)), space,
				layout.Rigid(material.CheckBox(th, &s.SGCreateAttach, "attach to this instance").Layout), space,
				layout.Rigid(button(&s.SGCreateBtn, "Create")),
			))

			if s.SGErr != "" {
				errText := s.SGErr
				children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					lbl := material.Body2(th, errText)
					lbl.Color = color.NRGBA{R: 220, G: 50, B: 50, A: 255}
					lbl.MaxLines = 4
					return layout.Inset{Top: unit.Dp(4)}.Layout(gtx, lbl.Layout)
				}))
			}

			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		})
	})
}

// drawRowBackground draws the background color of a row
func drawRowBackground(gtx layout.Context, col color.NRGBA, w layout.Widget) layout.Dimensions {
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			sz := gtx.Constraints.Min
			paint.FillShape(gtx.Ops, col, clip.Rect{Max: sz}.Op())
			return layout.Dimensions{Size: sz}
		}),
		layout.Stacked(w),
	)
}

// tabButton draws one of the view tabs in the top bar; the active tab is highlighted
func tabButton(gtx layout.Context, th *material.Theme, btn *widget.Clickable, label string, active bool) layout.Dimensions {
	b := material.Button(th, btn, label)
	b.Inset = layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(14), Right: unit.Dp(14)}
	if !active {
		b.Background = color.NRGBA{R: 225, G: 225, B: 225, A: 255}
		b.Color = color.NRGBA{R: 60, G: 60, B: 60, A: 255}
	}
	return layout.Inset{Right: unit.Dp(4)}.Layout(gtx, b.Layout)
}

// batchStatusColor colors AWS Batch states/statuses: green for healthy or
// finished, red for failures, blue for in-progress, grey for disabled.
func batchStatusColor(status string) color.NRGBA {
	switch status {
	case "ENABLED", "VALID", "SUCCEEDED":
		return color.NRGBA{R: 0, G: 130, B: 60, A: 255}
	case "INVALID", "FAILED":
		return color.NRGBA{R: 200, G: 40, B: 40, A: 255}
	case "DISABLED":
		return color.NRGBA{R: 130, G: 130, B: 130, A: 255}
	case "SUBMITTED", "PENDING", "RUNNABLE", "STARTING", "RUNNING", "CREATING", "UPDATING":
		return color.NRGBA{R: 0, G: 80, B: 180, A: 255}
	}
	return color.NRGBA{A: 255}
}

// batchCell is one table cell: text, column width (0 = take the rest) and an
// optional text color
type batchCell struct {
	text  string
	width unit.Dp
	color *color.NRGBA
}

// drawCellRow draws one table row of fixed-width cells (a width of 0 takes
// the remaining space). Shared by the Batch and Subnets views.
func drawCellRow(gtx layout.Context, th *material.Theme, bold bool, cells []batchCell) layout.Dimensions {
	var children []layout.FlexChild
	for _, c := range cells {
		c := c
		draw := func(gtx layout.Context) layout.Dimensions {
			if c.width > 0 {
				gtx.Constraints.Min.X = gtx.Dp(c.width)
				gtx.Constraints.Max.X = gtx.Dp(c.width)
			}
			lbl := material.Body2(th, c.text)
			lbl.MaxLines = 1
			if bold {
				lbl.Font.Weight = font.Bold
			}
			if c.color != nil {
				lbl.Color = *c.color
			}
			return layout.Inset{Right: unit.Dp(8)}.Layout(gtx, lbl.Layout)
		}
		if c.width > 0 {
			children = append(children, layout.Rigid(draw))
		} else {
			children = append(children, layout.Flexed(1, draw))
		}
	}
	return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, children...)
	})
}

// LayoutSubnetView draws the Subnets tab: one row per subnet, with a shaded
// band for every other VPC so subnets of the same VPC read as a group.
func LayoutSubnetView(gtx layout.Context, th *material.Theme, s *AppState) layout.Dimensions {
	s.SubnetList.Axis = layout.Vertical

	cell := func(text string, width unit.Dp) batchCell { return batchCell{text: text, width: width} }
	yesNo := func(b bool) string {
		if b {
			return "yes"
		}
		return "-"
	}
	green := color.NRGBA{R: 0, G: 130, B: 60, A: 255}
	blue := color.NRGBA{R: 0, G: 80, B: 180, A: 255}

	var rows []layout.Widget
	note := func(text string) {
		rows = append(rows, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				lbl := material.Body2(th, text)
				lbl.Color = color.NRGBA{R: 110, G: 110, B: 110, A: 255}
				return lbl.Layout(gtx)
			})
		})
	}

	if !s.SubnetLoaded {
		note("Press Refresh to load subnets.")
	} else {
		title := fmt.Sprintf("Subnets (%d)", len(s.Subnets))
		if s.SubnetLoadedVpc != "" {
			title += " in " + s.SubnetLoadedVpc
		}
		rows = append(rows, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(2), Left: unit.Dp(4)}.Layout(gtx, material.H6(th, title).Layout)
		})
		header := []batchCell{cell("Subnet ID", 220), cell("VPC", 200), cell("CIDR", 140), cell("AZ", 140),
			cell("State", 90), cell("Free IPs", 80), cell("Default", 70), cell("Public IP", 80), cell("Name", 0)}
		rows = append(rows, func(gtx layout.Context) layout.Dimensions {
			return drawRowBackground(gtx, color.NRGBA{R: 230, G: 230, B: 230, A: 255}, func(gtx layout.Context) layout.Dimensions {
				return drawCellRow(gtx, th, true, header)
			})
		})

		band := false
		prevVpc := ""
		for i, sn := range s.Subnets {
			if i > 0 && sn.VpcID != prevVpc {
				band = !band
			}
			prevVpc = sn.VpcID

			stateCell := cell(sn.State, 90)
			if sn.State == "available" {
				stateCell.color = &green
			} else {
				stateCell.color = &blue
			}
			cells := []batchCell{cell(sn.ID, 220), cell(sn.VpcID, 200), cell(sn.Cidr, 140), cell(sn.AZ, 140),
				stateCell, cell(sn.AvailableIPs, 80), cell(yesNo(sn.Default), 70), cell(yesNo(sn.PublicIP), 80), cell(sn.Name, 0)}
			shaded := band
			rows = append(rows, func(gtx layout.Context) layout.Dimensions {
				if shaded {
					return drawRowBackground(gtx, color.NRGBA{R: 245, G: 248, B: 252, A: 255}, func(gtx layout.Context) layout.Dimensions {
						return drawCellRow(gtx, th, false, cells)
					})
				}
				return drawCellRow(gtx, th, false, cells)
			})
		}
	}

	return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return material.List(th, &s.SubnetList).Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
			return rows[i](gtx)
		})
	})
}

// LayoutBatchView draws the AWS Batch tab: compute environments, job queues
// (click a queue to list its jobs) and the jobs of the selected queue.
func LayoutBatchView(gtx layout.Context, th *material.Theme, s *AppState) layout.Dimensions {
	s.BatchList.Axis = layout.Vertical

	cell := func(text string, width unit.Dp) batchCell { return batchCell{text: text, width: width} }
	status := func(text string, width unit.Dp) batchCell {
		c := batchStatusColor(text)
		return batchCell{text: text, width: width, color: &c}
	}
	drawCells := func(gtx layout.Context, bold bool, cells []batchCell) layout.Dimensions {
		return drawCellRow(gtx, th, bold, cells)
	}

	var rows []layout.Widget
	title := func(text string) {
		rows = append(rows, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(12), Bottom: unit.Dp(2), Left: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				lbl := material.H6(th, text)
				return lbl.Layout(gtx)
			})
		})
	}
	header := func(cells ...batchCell) {
		rows = append(rows, func(gtx layout.Context) layout.Dimensions {
			return drawRowBackground(gtx, color.NRGBA{R: 230, G: 230, B: 230, A: 255}, func(gtx layout.Context) layout.Dimensions {
				return drawCells(gtx, true, cells)
			})
		})
	}
	note := func(text string) {
		rows = append(rows, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				lbl := material.Body2(th, text)
				lbl.Color = color.NRGBA{R: 110, G: 110, B: 110, A: 255}
				return lbl.Layout(gtx)
			})
		})
	}

	if !s.BatchLoaded {
		note("Press Refresh to load AWS Batch resources.")
	} else {
		title("Compute Environments")
		header(cell("Name", 240), cell("Type", 100), cell("State", 100), cell("Status", 100), cell("Resource", 120), cell("Min/Desired/Max", 0))
		if len(s.BatchEnvs) == 0 {
			note("(none)")
		}
		for _, e := range s.BatchEnvs {
			cells := []batchCell{cell(e.Name, 240), cell(e.Type, 100), status(e.State, 100), status(e.Status, 100), cell(e.ResourceType, 120), cell(e.VCPUs, 0)}
			rows = append(rows, func(gtx layout.Context) layout.Dimensions { return drawCells(gtx, false, cells) })
		}

		title("Job Queues")
		note("Click a queue to list its jobs.")
		header(cell("Name", 240), cell("State", 100), cell("Status", 100), cell("Priority", 0))
		if len(s.BatchQueues) == 0 {
			note("(none)")
		}
		for i, q := range s.BatchQueues {
			if i >= len(s.BatchQueueBtns) {
				break
			}
			btn := &s.BatchQueueBtns[i]
			selected := q.Name == s.BatchSelectedQueue
			cells := []batchCell{cell(q.Name, 240), status(q.State, 100), status(q.Status, 100), cell(q.Priority, 0)}
			rows = append(rows, func(gtx layout.Context) layout.Dimensions {
				return btn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					if selected {
						return drawRowBackground(gtx, color.NRGBA{R: 220, G: 235, B: 255, A: 255}, func(gtx layout.Context) layout.Dimensions {
							return drawCells(gtx, true, cells)
						})
					}
					return drawCells(gtx, false, cells)
				})
			})
		}

		if s.BatchSelectedQueue != "" {
			title("Jobs: " + s.BatchSelectedQueue)
			header(cell("Job ID", 320), cell("Name", 300), cell("Status", 110), cell("Reason", 0))
			if len(s.BatchJobs) == 0 {
				note("(no jobs; finished jobs are kept for about 7 days)")
			}
			for _, j := range s.BatchJobs {
				cells := []batchCell{cell(j.ID, 320), cell(j.Name, 300), status(j.Status, 110), cell(j.Reason, 0)}
				rows = append(rows, func(gtx layout.Context) layout.Dimensions { return drawCells(gtx, false, cells) })
			}
		}
	}

	return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return material.List(th, &s.BatchList).Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
			return rows[i](gtx)
		})
	})
}

// formatSize renders a byte count as B / KB / MB / ... (1024-based)
func formatSize(n int64) string {
	const unitSize = 1024
	if n < unitSize {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unitSize), 0
	for m := n / unitSize; m >= unitSize; m /= unitSize {
		div *= unitSize
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

// s3Date shortens an RFC3339 timestamp to "YYYY-MM-DD HH:MM:SS" for display
func s3Date(t string) string {
	t = strings.Replace(t, "T", " ", 1)
	if len(t) >= 19 {
		return t[:19]
	}
	return t
}

// LayoutS3View draws the S3 tab: buckets on the left (click one to list its
// objects) and the objects of the selected bucket on the right. Each pane
// scrolls on its own.
func LayoutS3View(gtx layout.Context, th *material.Theme, s *AppState) layout.Dimensions {
	s.S3BucketList.Axis = layout.Vertical
	s.S3ObjectList.Axis = layout.Vertical

	cell := func(text string, width unit.Dp) batchCell { return batchCell{text: text, width: width} }
	gray := color.NRGBA{R: 110, G: 110, B: 110, A: 255}
	headerBg := color.NRGBA{R: 230, G: 230, B: 230, A: 255}

	title := func(text string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(2), Left: unit.Dp(4)}.Layout(gtx, material.H6(th, text).Layout)
		}
	}
	note := func(text string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				lbl := material.Body2(th, text)
				lbl.Color = gray
				return lbl.Layout(gtx)
			})
		}
	}
	header := func(cells ...batchCell) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return drawRowBackground(gtx, headerBg, func(gtx layout.Context) layout.Dimensions {
				return drawCellRow(gtx, th, true, cells)
			})
		}
	}
	list := func(l *widget.List, rows []layout.Widget) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return material.List(th, l).Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
				return rows[i](gtx)
			})
		}
	}

	// Left pane: buckets
	var bucketRows []layout.Widget
	if !s.S3Loaded {
		bucketRows = append(bucketRows, note("Press Refresh to load S3 buckets."))
	} else {
		bucketRows = append(bucketRows,
			title(fmt.Sprintf("Buckets (%d)", len(s.S3Buckets))),
			note("Click a bucket to list its objects."),
			header(cell("Name", 0), cell("Created", 90)))
		for i, b := range s.S3Buckets {
			if i >= len(s.S3BucketBtns) {
				break
			}
			btn := &s.S3BucketBtns[i]
			selected := b.Name == s.S3SelectedBucket
			created := s3Date(b.Created)
			if len(created) >= 10 {
				created = created[:10]
			}
			cells := []batchCell{cell(b.Name, 0), cell(created, 90)}
			bucketRows = append(bucketRows, func(gtx layout.Context) layout.Dimensions {
				return btn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					if selected {
						return drawRowBackground(gtx, color.NRGBA{R: 220, G: 235, B: 255, A: 255}, func(gtx layout.Context) layout.Dimensions {
							return drawCellRow(gtx, th, true, cells)
						})
					}
					return drawCellRow(gtx, th, false, cells)
				})
			})
		}
	}

	// Right pane: objects of the selected bucket
	var objectRows []layout.Widget
	if s.S3SelectedBucket == "" {
		if s.S3Loaded {
			objectRows = append(objectRows, note("Select a bucket on the left."))
		}
	} else {
		var total int64
		for _, o := range s.S3Objects {
			total += o.Size
		}
		t := "Objects: " + s.S3SelectedBucket
		if s.S3LoadedPrefix != "" {
			t += " / " + s.S3LoadedPrefix
		}
		count := fmt.Sprintf("%d", len(s.S3Objects))
		if s.S3Truncated {
			count += "+"
		}
		objectRows = append(objectRows,
			title(fmt.Sprintf("%s (%s, %s)", t, count, formatSize(total))),
			header(cell("Key", 0), cell("Size", 90), cell("Last Modified", 160), cell("Class", 110)))
		if len(s.S3Objects) == 0 {
			objectRows = append(objectRows, note("(no objects)"))
		}
		for _, o := range s.S3Objects {
			cells := []batchCell{cell(o.Key, 0), cell(formatSize(o.Size), 90), cell(s3Date(o.LastModified), 160), cell(o.StorageClass, 110)}
			objectRows = append(objectRows, func(gtx layout.Context) layout.Dimensions {
				return drawCellRow(gtx, th, false, cells)
			})
		}
		if s.S3Truncated {
			objectRows = append(objectRows, note("Only the first objects are shown. Enter a Prefix to narrow the list."))
		}
	}

	return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				w := gtx.Dp(unit.Dp(320))
				gtx.Constraints.Min.X, gtx.Constraints.Max.X = w, w
				gtx.Constraints.Min.Y = gtx.Constraints.Max.Y
				return list(&s.S3BucketList, bucketRows)(gtx)
			}),
			// vertical divider between the panes
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				size := image.Pt(gtx.Dp(unit.Dp(1)), gtx.Constraints.Max.Y)
				defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
				paint.ColorOp{Color: color.NRGBA{R: 200, G: 200, B: 200, A: 255}}.Add(gtx.Ops)
				paint.PaintOp{}.Add(gtx.Ops)
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
			layout.Flexed(1, list(&s.S3ObjectList, objectRows)),
		)
	})
}
