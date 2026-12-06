package branding

import "github.com/vivaui/viva/gfx"

// Vector glyphs shared across the desktop app and the Viva WebAssembly website.
var (
	IconPlus = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 5), gfx.LineTo(12, 19),
			gfx.MoveTo(5, 12), gfx.LineTo(19, 12),
		},
	}

	IconPlay = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(6, 4), gfx.LineTo(20, 12), gfx.LineTo(6, 20), gfx.ClosePath(),
		},
	}

	IconPause = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(7, 4), gfx.LineTo(7, 20),
			gfx.MoveTo(17, 4), gfx.LineTo(17, 20),
		},
	}

	IconSearch = gfx.Icon{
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

	IconSun = gfx.Icon{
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
			gfx.MoveTo(4.93, 4.93), gfx.LineTo(6.34, 6.34),
			gfx.MoveTo(17.66, 17.66), gfx.LineTo(19.07, 19.07),
			gfx.MoveTo(2, 12), gfx.LineTo(4, 12),
			gfx.MoveTo(20, 12), gfx.LineTo(22, 12),
			gfx.MoveTo(6.34, 17.66), gfx.LineTo(4.93, 19.07),
			gfx.MoveTo(19.07, 4.93), gfx.LineTo(17.66, 6.34),
		},
	}

	IconMoon = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(21, 12.79),
			gfx.QuadTo(20.6, 19.5, 13.8, 20.8),
			gfx.QuadTo(6.4, 21.3, 3.6, 14.3),
			gfx.QuadTo(2.4, 7.2, 9.2, 3.4),
			gfx.QuadTo(10.6, 3.0, 11.2, 3.2),
			gfx.QuadTo(9.4, 8.6, 13.5, 12.6),
			gfx.QuadTo(16.9, 15.2, 21, 12.79),
			gfx.ClosePath(),
		},
	}

	IconDownload = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 3), gfx.LineTo(12, 15),
			gfx.MoveTo(7, 10), gfx.LineTo(12, 15), gfx.LineTo(17, 10),
			gfx.MoveTo(5, 19), gfx.LineTo(19, 19),
		},
	}

	IconExternal = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(14, 3), gfx.LineTo(21, 3), gfx.LineTo(21, 10),
			gfx.MoveTo(10, 14), gfx.LineTo(21, 3),
			gfx.MoveTo(21, 14), gfx.LineTo(21, 19),
			gfx.QuadTo(21, 21, 19, 21),
			gfx.LineTo(5, 21),
			gfx.QuadTo(3, 21, 3, 19),
			gfx.LineTo(3, 5),
			gfx.QuadTo(3, 3, 5, 3),
			gfx.LineTo(10, 3),
		},
	}

	IconGitHub = gfx.Icon{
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

	IconCopy = gfx.Icon{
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

	IconCheck = gfx.Icon{
		ViewBox: 24,
		Stroke:  2.2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(5, 12.5), gfx.LineTo(9.5, 17), gfx.LineTo(19, 7.5),
		},
	}

	IconTerminal = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(4, 17), gfx.LineTo(10, 11), gfx.LineTo(4, 5),
			gfx.MoveTo(12, 19), gfx.LineTo(20, 19),
		},
	}

	IconGlobe = gfx.Icon{
		ViewBox: 24,
		Stroke:  1.9,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(12, 2),
			gfx.QuadTo(22, 2, 22, 12),
			gfx.QuadTo(22, 22, 12, 22),
			gfx.QuadTo(2, 22, 2, 12),
			gfx.QuadTo(2, 2, 12, 2),
			gfx.MoveTo(2, 12), gfx.LineTo(22, 12),
			gfx.MoveTo(12, 2),
			gfx.QuadTo(16, 12, 12, 22),
			gfx.MoveTo(12, 2),
			gfx.QuadTo(8, 12, 12, 22),
		},
	}
)
