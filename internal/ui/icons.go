package ui

import "github.com/vivaui/viva/gfx"

// Vector glyphs used throughout the VivaZipline UI (24x24 Lucide-compatible grid).
var (
	iconPlus = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 5), gfx.LineTo(12, 19),
			gfx.MoveTo(5, 12), gfx.LineTo(19, 12),
		},
	}

	iconPlay = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(6, 4), gfx.LineTo(20, 12), gfx.LineTo(6, 20), gfx.ClosePath(),
		},
	}

	iconPause = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(7, 4), gfx.LineTo(7, 20),
			gfx.MoveTo(17, 4), gfx.LineTo(17, 20),
		},
	}

	iconTrash = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(3, 6), gfx.LineTo(21, 6),
			gfx.MoveTo(8, 6), gfx.LineTo(9, 4), gfx.LineTo(15, 4), gfx.LineTo(16, 6),
			gfx.MoveTo(19, 6), gfx.LineTo(18, 20), gfx.LineTo(6, 20), gfx.LineTo(5, 6),
			gfx.MoveTo(10, 11), gfx.LineTo(10, 16),
			gfx.MoveTo(14, 11), gfx.LineTo(14, 16),
		},
	}

	iconSearch = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(11, 4),
			gfx.QuadTo(18, 4, 18, 11),
			gfx.QuadTo(18, 18, 11, 18),
			gfx.QuadTo(4, 18, 4, 11),
			gfx.QuadTo(4, 4, 11, 4),
			gfx.MoveTo(21, 21), gfx.LineTo(16.2, 16.2),
		},
	}

	iconCross = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(18, 6), gfx.LineTo(6, 18),
			gfx.MoveTo(6, 6), gfx.LineTo(18, 18),
		},
	}

	iconSun = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 8),
			gfx.QuadTo(16, 8, 16, 12),
			gfx.QuadTo(16, 16, 12, 16),
			gfx.QuadTo(8, 16, 8, 12),
			gfx.QuadTo(8, 8, 12, 8),
			gfx.MoveTo(12, 2), gfx.LineTo(12, 4),
			gfx.MoveTo(12, 20), gfx.LineTo(12, 22),
			gfx.MoveTo(4.9, 4.9), gfx.LineTo(6.3, 6.3),
			gfx.MoveTo(17.7, 17.7), gfx.LineTo(19.1, 19.1),
			gfx.MoveTo(2, 12), gfx.LineTo(4, 12),
			gfx.MoveTo(20, 12), gfx.LineTo(22, 12),
			gfx.MoveTo(6.3, 17.7), gfx.LineTo(4.9, 19.1),
			gfx.MoveTo(19.1, 4.9), gfx.LineTo(17.7, 6.3),
		},
	}

	iconMoon = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(20.5, 14.5),
			gfx.QuadTo(19, 20.5, 12.5, 21),
			gfx.QuadTo(5.5, 20.5, 3.5, 13.5),
			gfx.QuadTo(3.5, 5.5, 11.5, 3.5),
			gfx.QuadTo(9, 9.5, 12.5, 13),
			gfx.QuadTo(15.5, 16, 20.5, 14.5),
		},
	}

	iconSettings = gfx.Icon{
		ViewBox: 24.0,
		Stroke:  2.0,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12.22, 2.0),
			gfx.LineTo(11.78, 2.0),
			gfx.CubicTo(10.6754, 2.0, 9.78, 2.89543, 9.78, 4.0),
			gfx.LineTo(9.78, 4.18),
			gfx.CubicTo(9.77927, 4.8938, 9.39817, 5.5531, 8.78, 5.91),
			gfx.LineTo(8.35, 6.16),
			gfx.CubicTo(7.7312, 6.51727, 6.9688, 6.51727, 6.35, 6.16),
			gfx.LineTo(6.2, 6.08),
			gfx.CubicTo(5.24441, 5.52877, 4.02293, 5.85539, 3.47, 6.81),
			gfx.LineTo(3.25, 7.19),
			gfx.CubicTo(2.69877, 8.14559, 3.02539, 9.36707, 3.98, 9.92),
			gfx.LineTo(4.13, 10.02),
			gfx.CubicTo(4.74509, 10.3751, 5.12571, 11.0298, 5.13, 11.74),
			gfx.LineTo(5.13, 12.25),
			gfx.CubicTo(5.13285, 12.9674, 4.75127, 13.6313, 4.13, 13.99),
			gfx.LineTo(3.98, 14.08),
			gfx.CubicTo(3.02539, 14.6329, 2.69877, 15.8544, 3.25, 16.81),
			gfx.LineTo(3.47, 17.19),
			gfx.CubicTo(4.02293, 18.1446, 5.24441, 18.4712, 6.2, 17.92),
			gfx.LineTo(6.35, 17.84),
			gfx.CubicTo(6.9688, 17.4827, 7.7312, 17.4827, 8.35, 17.84),
			gfx.LineTo(8.78, 18.09),
			gfx.CubicTo(9.39817, 18.4469, 9.77927, 19.1062, 9.78, 19.82),
			gfx.LineTo(9.78, 20.0),
			gfx.CubicTo(9.78, 21.1046, 10.6754, 22.0, 11.78, 22.0),
			gfx.LineTo(12.22, 22.0),
			gfx.CubicTo(13.3246, 22.0, 14.22, 21.1046, 14.22, 20.0),
			gfx.LineTo(14.22, 19.82),
			gfx.CubicTo(14.2207, 19.1062, 14.6018, 18.4469, 15.22, 18.09),
			gfx.LineTo(15.65, 17.84),
			gfx.CubicTo(16.2688, 17.4827, 17.0312, 17.4827, 17.65, 17.84),
			gfx.LineTo(17.8, 17.92),
			gfx.CubicTo(18.7556, 18.4712, 19.9771, 18.1446, 20.53, 17.19),
			gfx.LineTo(20.75, 16.8),
			gfx.CubicTo(21.3012, 15.8444, 20.9746, 14.6229, 20.02, 14.07),
			gfx.LineTo(19.87, 13.99),
			gfx.CubicTo(19.2487, 13.6313, 18.8672, 12.9674, 18.87, 12.25),
			gfx.LineTo(18.87, 11.75),
			gfx.CubicTo(18.8672, 11.0326, 19.2487, 10.3687, 19.87, 10.01),
			gfx.LineTo(20.02, 9.92),
			gfx.CubicTo(20.9746, 9.36707, 21.3012, 8.14559, 20.75, 7.19),
			gfx.LineTo(20.53, 6.81),
			gfx.CubicTo(19.9771, 5.85539, 18.7556, 5.52877, 17.8, 6.08),
			gfx.LineTo(17.65, 6.16),
			gfx.CubicTo(17.0312, 6.51727, 16.2688, 6.51727, 15.65, 6.16),
			gfx.LineTo(15.22, 5.91),
			gfx.CubicTo(14.6018, 5.5531, 14.2207, 4.8938, 14.22, 4.18),
			gfx.LineTo(14.22, 4.0),
			gfx.CubicTo(14.22, 2.89543, 13.3246, 2.0, 12.22, 2.0),
			gfx.ClosePath(),
			gfx.MoveTo(15.0, 12.0),
			gfx.CubicTo(15.0, 13.6569, 13.6569, 15.0, 12.0, 15.0),
			gfx.CubicTo(10.3431, 15.0, 9.0, 13.6569, 9.0, 12.0),
			gfx.CubicTo(9.0, 10.3431, 10.3431, 9.0, 12.0, 9.0),
			gfx.CubicTo(13.6569, 9.0, 15.0, 10.3431, 15.0, 12.0),
			gfx.ClosePath(),
		},
	}

	iconFolder = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(3, 7), gfx.LineTo(3, 18),
			gfx.QuadTo(3, 20, 5, 20),
			gfx.LineTo(19, 20),
			gfx.QuadTo(21, 20, 21, 18),
			gfx.LineTo(21, 9),
			gfx.QuadTo(21, 7, 19, 7),
			gfx.LineTo(12, 7), gfx.LineTo(10, 4), gfx.LineTo(5, 4),
			gfx.QuadTo(3, 4, 3, 7),
		},
	}

	iconExternal = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(15, 3), gfx.LineTo(21, 3), gfx.LineTo(21, 9),
			gfx.MoveTo(10, 14), gfx.LineTo(21, 3),
			gfx.MoveTo(18, 13), gfx.LineTo(18, 19),
			gfx.QuadTo(18, 21, 16, 21),
			gfx.LineTo(5, 21),
			gfx.QuadTo(3, 21, 3, 19),
			gfx.LineTo(3, 8),
			gfx.QuadTo(3, 6, 5, 6),
			gfx.LineTo(11, 6),
		},
	}

	iconMore = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(5, 12), gfx.LineTo(5.1, 12),
			gfx.MoveTo(12, 12), gfx.LineTo(12.1, 12),
			gfx.MoveTo(19, 12), gfx.LineTo(19.1, 12),
		},
	}

	iconDownload = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 3), gfx.LineTo(12, 15),
			gfx.MoveTo(7, 10), gfx.LineTo(12, 15), gfx.LineTo(17, 10),
			gfx.MoveTo(4, 17), gfx.LineTo(4, 19),
			gfx.QuadTo(4, 21, 6, 21),
			gfx.LineTo(18, 21),
			gfx.QuadTo(20, 21, 20, 19),
			gfx.LineTo(20, 17),
		},
	}

	iconCheckCircle = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(9, 12), gfx.LineTo(11, 14), gfx.LineTo(15, 10),
			gfx.MoveTo(12, 3),
			gfx.QuadTo(21, 3, 21, 12),
			gfx.QuadTo(21, 21, 12, 21),
			gfx.QuadTo(3, 21, 3, 12),
			gfx.QuadTo(3, 3, 12, 3),
		},
	}

	iconLayers = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 3), gfx.LineTo(3, 8), gfx.LineTo(12, 13), gfx.LineTo(21, 8), gfx.ClosePath(),
			gfx.MoveTo(3, 12), gfx.LineTo(12, 17), gfx.LineTo(21, 12),
			gfx.MoveTo(3, 16), gfx.LineTo(12, 21), gfx.LineTo(21, 16),
		},
	}

	iconClock = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 3),
			gfx.QuadTo(21, 3, 21, 12),
			gfx.QuadTo(21, 21, 12, 21),
			gfx.QuadTo(3, 21, 3, 12),
			gfx.QuadTo(3, 3, 12, 3),
			gfx.MoveTo(12, 7), gfx.LineTo(12, 12), gfx.LineTo(16, 14),
		},
	}

	iconFilm = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(4, 4), gfx.LineTo(20, 4), gfx.LineTo(20, 20), gfx.LineTo(4, 20), gfx.ClosePath(),
			gfx.MoveTo(8, 4), gfx.LineTo(8, 20),
			gfx.MoveTo(16, 4), gfx.LineTo(16, 20),
			gfx.MoveTo(4, 12), gfx.LineTo(20, 12),
		},
	}

	iconLink = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(10, 13), gfx.LineTo(14, 9),
			gfx.MoveTo(13, 17), gfx.LineTo(10, 20),
			gfx.QuadTo(5, 21, 4, 16),
			gfx.LineTo(7, 13),
			gfx.MoveTo(11, 7), gfx.LineTo(14, 4),
			gfx.QuadTo(19, 3, 20, 8),
			gfx.LineTo(17, 11),
		},
	}

	iconActivity = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(3, 12), gfx.LineTo(7, 12), gfx.LineTo(10, 4), gfx.LineTo(14, 20), gfx.LineTo(17, 12), gfx.LineTo(21, 12),
		},
	}

	iconInfo = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 3),
			gfx.QuadTo(21, 3, 21, 12),
			gfx.QuadTo(21, 21, 12, 21),
			gfx.QuadTo(3, 21, 3, 12),
			gfx.QuadTo(3, 3, 12, 3),
			gfx.MoveTo(12, 16), gfx.LineTo(12, 12),
			gfx.MoveTo(12, 8), gfx.LineTo(12.1, 8),
		},
	}

	iconRefresh = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(21, 12),
			gfx.QuadTo(21, 4, 12, 4),
			gfx.QuadTo(6.8, 4, 4.4, 7.6),
			gfx.MoveTo(3, 4), gfx.LineTo(4.2, 8), gfx.LineTo(8, 6.8),
			gfx.MoveTo(3, 12),
			gfx.QuadTo(3, 20, 12, 20),
			gfx.QuadTo(17.2, 20, 19.6, 16.4),
			gfx.MoveTo(21, 20), gfx.LineTo(19.8, 16), gfx.LineTo(16, 17.2),
		},
	}

	iconGitHub = gfx.Icon{
		ViewBox: 24,
		Stroke:  1.9,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(9, 19),
			gfx.CubicTo(4, 20.5, 4, 16.5, 2, 16),
			gfx.MoveTo(15, 22),
			gfx.LineTo(15, 18.13),
			gfx.CubicTo(15.0375, 17.65, 14.97, 17.17, 14.8, 16.73),
			gfx.CubicTo(17.94, 16.38, 21.24, 15.19, 21.24, 9.73),
			gfx.CubicTo(21.24, 8.33, 20.75, 6.98, 19.85, 5.91),
			gfx.CubicTo(20.26, 4.78, 20.23, 3.53, 19.76, 2.42),
			gfx.CubicTo(19.76, 2.42, 18.67, 2.07, 16.1, 3.81),
			gfx.CubicTo(13.99, 3.24, 11.77, 3.24, 9.66, 3.81),
			gfx.CubicTo(7.09, 2.07, 6, 2.42, 6, 2.42),
			gfx.CubicTo(5.53, 3.53, 5.5, 4.78, 5.91, 5.91),
			gfx.CubicTo(5.01, 6.98, 4.52, 8.33, 4.52, 9.73),
			gfx.CubicTo(4.52, 15.18, 7.82, 16.37, 10.96, 16.73),
			gfx.CubicTo(10.79, 17.17, 10.72, 17.65, 10.76, 18.13),
			gfx.LineTo(10.76, 22),
		},
	}

	iconCopy = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(10, 8),
			gfx.LineTo(19, 8),
			gfx.QuadTo(21, 8, 21, 10),
			gfx.LineTo(21, 19),
			gfx.QuadTo(21, 21, 19, 21),
			gfx.LineTo(10, 21),
			gfx.QuadTo(8, 21, 8, 19),
			gfx.LineTo(8, 10),
			gfx.QuadTo(8, 8, 10, 8),
			gfx.ClosePath(),
			gfx.MoveTo(4, 15),
			gfx.QuadTo(3, 15, 3, 13),
			gfx.LineTo(3, 5),
			gfx.QuadTo(3, 3, 5, 3),
			gfx.LineTo(13, 3),
			gfx.QuadTo(15, 3, 15, 4),
		},
	}

	iconQR = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(3, 3), gfx.LineTo(9, 3), gfx.LineTo(9, 9), gfx.LineTo(3, 9), gfx.ClosePath(),
			gfx.MoveTo(15, 3), gfx.LineTo(21, 3), gfx.LineTo(21, 9), gfx.LineTo(15, 9), gfx.ClosePath(),
			gfx.MoveTo(3, 15), gfx.LineTo(9, 15), gfx.LineTo(9, 21), gfx.LineTo(3, 21), gfx.ClosePath(),
			gfx.MoveTo(15, 15), gfx.LineTo(15, 21),
			gfx.MoveTo(15, 15), gfx.LineTo(21, 15),
			gfx.MoveTo(19, 19), gfx.LineTo(21, 19),
			gfx.MoveTo(21, 15), gfx.LineTo(21, 21),
		},
	}

	iconGlobe = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 3),
			gfx.QuadTo(21, 3, 21, 12),
			gfx.QuadTo(21, 21, 12, 21),
			gfx.QuadTo(3, 21, 3, 12),
			gfx.QuadTo(3, 3, 12, 3),
			gfx.MoveTo(3, 12), gfx.LineTo(21, 12),
			gfx.MoveTo(12, 3), gfx.QuadTo(16, 12, 12, 21),
			gfx.MoveTo(12, 3), gfx.QuadTo(8, 12, 12, 21),
		},
	}

	iconArchive = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(3, 4), gfx.LineTo(21, 4), gfx.LineTo(21, 8), gfx.LineTo(3, 8), gfx.ClosePath(),
			gfx.MoveTo(5, 8), gfx.LineTo(5, 20), gfx.LineTo(19, 20), gfx.LineTo(19, 8),
			gfx.MoveTo(10, 12), gfx.LineTo(14, 12),
		},
	}

	iconShield = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 3),
			gfx.LineTo(19, 6),
			gfx.LineTo(19, 12),
			gfx.QuadTo(19, 18, 12, 21),
			gfx.QuadTo(5, 18, 5, 12),
			gfx.LineTo(5, 6),
			gfx.ClosePath(),
			gfx.MoveTo(9, 12), gfx.LineTo(11, 14), gfx.LineTo(15, 10),
		},
	}

	iconCommand = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(7, 9), gfx.LineTo(17, 9), gfx.LineTo(17, 15), gfx.LineTo(7, 15), gfx.ClosePath(),
			gfx.MoveTo(7, 9), gfx.LineTo(5, 9), gfx.QuadTo(3, 9, 3, 7), gfx.QuadTo(3, 5, 5, 5), gfx.QuadTo(7, 5, 7, 7), gfx.LineTo(7, 9),
			gfx.MoveTo(17, 9), gfx.LineTo(19, 9), gfx.QuadTo(21, 9, 21, 7), gfx.QuadTo(21, 5, 19, 5), gfx.QuadTo(17, 5, 17, 7), gfx.LineTo(17, 9),
			gfx.MoveTo(7, 15), gfx.LineTo(5, 15), gfx.QuadTo(3, 15, 3, 17), gfx.QuadTo(3, 19, 5, 19), gfx.QuadTo(7, 19, 7, 17), gfx.LineTo(7, 15),
			gfx.MoveTo(17, 15), gfx.LineTo(19, 15), gfx.QuadTo(21, 15, 21, 17), gfx.QuadTo(21, 19, 19, 19), gfx.QuadTo(17, 19, 17, 17), gfx.LineTo(17, 15),
		},
	}

	iconUpload = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 16), gfx.LineTo(12, 4),
			gfx.MoveTo(7, 9), gfx.LineTo(12, 4), gfx.LineTo(17, 9),
			gfx.MoveTo(4, 17), gfx.LineTo(4, 20), gfx.LineTo(20, 20), gfx.LineTo(20, 17),
		},
	}

	iconChevronDown = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(6, 9), gfx.LineTo(12, 15), gfx.LineTo(18, 9),
		},
	}

	iconCheck = gfx.Icon{
		ViewBox: 24,
		Stroke:  2.2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(5, 13), gfx.LineTo(9.5, 17.5), gfx.LineTo(19, 7),
		},
	}
)
