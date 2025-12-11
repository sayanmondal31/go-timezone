package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call34(lat, lng float64) int {
	if lng < 49.288299 {
		if lat < 52.387711 {
			if lng < 45.089563 {
				if lng < 43.501662 {
					if lng < 43.124133 {
						if tzpolygon.Poly[2203].Contains(lat, lng) {
							return 360
						} else {
							return 350
						}
					} else {
						if tzpolygon.Poly[2204].Contains(lat, lng) {
							return 350
						} else {
							return 360
						}
					}
				} else if lng < 43.878043 {
					if tzpolygon.Poly[2205].Contains(lat, lng) {
						return 350
					} else {
						return 360
					}
				} else if lng < 44.388141 {
					if tzpolygon.Poly[2206].Contains(lat, lng) {
						return 350
					} else {
						return 360
					}
				} else {
					if tzpolygon.Poly[2207].Contains(lat, lng) {
						return 350
					} else {
						return 360
					}
				}
			} else if lng < 45.307564 {
				if lng < 45.260551 {
					if tzpolygon.Poly[2208].Contains(lat, lng) {
						return 350
					} else {
						return 360
					}
				} else {
					if tzpolygon.Poly[2209].Contains(lat, lng) {
						return 350
					} else {
						return 360
					}
				}
			} else if lng < 45.360905 {
				if tzpolygon.Poly[2210].Contains(lat, lng) {
					return 350
				} else {
					return 360
				}
			} else if lng < 45.430033 {
				if tzpolygon.Poly[2211].Contains(lat, lng) {
					return 350
				} else {
					return 360
				}
			} else {
				if tzpolygon.Poly[2212].Contains(lat, lng) {
					return 357
				} else {
					return 360
				}
			}
		} else if lng < 45.273475 {
			if lng < 43.925487 {
				if lng < 43.344869 {
					if tzpolygon.Poly[2213].Contains(lat, lng) {
						return 360
					} else {
						return 350
					}
				} else if lng < 43.848071 {
					if tzpolygon.Poly[2214].Contains(lat, lng) {
						return 360
					} else {
						return 350
					}
				} else {
					if tzpolygon.Poly[2215].Contains(lat, lng) {
						return 360
					} else {
						return 350
					}
				}
			} else if lng < 44.892499 {
				if tzpolygon.Poly[2216].Contains(lat, lng) {
					return 360
				} else {
					return 350
				}
			} else if lng < 45.217066 {
				if tzpolygon.Poly[2217].Contains(lat, lng) {
					return 360
				} else {
					return 350
				}
			} else {
				if tzpolygon.Poly[2218].Contains(lat, lng) {
					return 360
				} else {
					return 350
				}
			}
		} else if lng < 45.426670 {
			if lng < 45.355728 {
				if tzpolygon.Poly[2219].Contains(lat, lng) {
					return 360
				} else {
					return 350
				}
			} else {
				if tzpolygon.Poly[2220].Contains(lat, lng) {
					return 360
				} else {
					return 350
				}
			}
		} else if lng < 47.357484 {
			if lat < 53.639578 {
				if lng < 46.392077 {
					if tzpolygon.Poly[2221].Contains(lat, lng) {
						return 360
					} else {
						return 350
					}
				} else if lat < 53.013644 {
					if tzpolygon.Poly[2222].Contains(lat, lng) {
						return 350
					}
					if tzpolygon.Poly[2223].Contains(lat, lng) {
						return 367
					} else {
						return 360
					}
				} else {
					if tzpolygon.Poly[2224].Contains(lat, lng) {
						return 367
					} else {
						return 350
					}
				}
			} else if lng < 46.392077 {
				if tzpolygon.Poly[2225].Contains(lat, lng) {
					return 367
				}
				if tzpolygon.Poly[2226].Contains(lat, lng) {
					return 367
				} else {
					return 350
				}
			} else if lat < 54.265512 {
				if tzpolygon.Poly[2227].Contains(lat, lng) {
					return 367
				} else {
					return 350
				}
			} else {
				if tzpolygon.Poly[2228].Contains(lat, lng) {
					return 367
				}
				if tzpolygon.Poly[2229].Contains(lat, lng) {
					return 367
				} else {
					return 350
				}
			}
		} else if lat < 53.639578 {
			if lng < 48.322892 {
				if lat < 53.013644 {
					if tzpolygon.Poly[2230].Contains(lat, lng) {
						return 357
					}
					if tzpolygon.Poly[2231].Contains(lat, lng) {
						return 357
					}
					if tzpolygon.Poly[2232].Contains(lat, lng) {
						return 360
					} else {
						return 367
					}
				} else {
					if tzpolygon.Poly[2233].Contains(lat, lng) {
						return 357
					} else {
						return 367
					}
				}
			} else {
				if tzpolygon.Poly[2234].Contains(lat, lng) {
					return 360
				}
				if tzpolygon.Poly[2235].Contains(lat, lng) {
					return 360
				}
				if tzpolygon.Poly[2236].Contains(lat, lng) {
					return 367
				}
				if tzpolygon.Poly[2237].Contains(lat, lng) {
					return 367
				}
				if tzpolygon.Poly[2238].Contains(lat, lng) {
					return 367
				} else {
					return 357
				}
			}
		} else if lng < 48.322892 {
			if tzpolygon.Poly[2239].Contains(lat, lng) {
				return 350
			} else {
				return 367
			}
		} else {
			if tzpolygon.Poly[2240].Contains(lat, lng) {
				return 350
			}
			if tzpolygon.Poly[2241].Contains(lat, lng) {
				return 357
			}
			if tzpolygon.Poly[2242].Contains(lat, lng) {
				return 357
			} else {
				return 367
			}
		}
	} else if lat < 52.486204 {
		if lng < 53.016204 {
			if lng < 51.152252 {
				if lng < 50.220275 {
					if tzpolygon.Poly[2243].Contains(lat, lng) {
						return 265
					}
					if tzpolygon.Poly[2244].Contains(lat, lng) {
						return 357
					}
					if tzpolygon.Poly[2245].Contains(lat, lng) {
						return 357
					} else {
						return 360
					}
				} else if lat < 51.866906 {
					if tzpolygon.Poly[2246].Contains(lat, lng) {
						return 293
					}
					if tzpolygon.Poly[2247].Contains(lat, lng) {
						return 357
					}
					if tzpolygon.Poly[2248].Contains(lat, lng) {
						return 360
					} else {
						return 265
					}
				} else {
					if tzpolygon.Poly[2249].Contains(lat, lng) {
						return 293
					}
					if tzpolygon.Poly[2250].Contains(lat, lng) {
						return 360
					}
					if tzpolygon.Poly[2251].Contains(lat, lng) {
						return 360
					} else {
						return 357
					}
				}
			} else if lng < 52.084228 {
				if tzpolygon.Poly[2252].Contains(lat, lng) {
					return 265
				}
				if tzpolygon.Poly[2253].Contains(lat, lng) {
					return 357
				} else {
					return 293
				}
			} else {
				if tzpolygon.Poly[2254].Contains(lat, lng) {
					return 293
				} else {
					return 265
				}
			}
		} else {
			if tzpolygon.Poly[2255].Contains(lat, lng) {
				return 293
			} else {
				return 265
			}
		}
	} else if lng < 50.243401 {
		if lat < 54.219528 {
			if tzpolygon.Poly[2256].Contains(lat, lng) {
				return 367
			} else {
				return 357
			}
		} else {
			if tzpolygon.Poly[2257].Contains(lat, lng) {
				return 350
			}
			if tzpolygon.Poly[2258].Contains(lat, lng) {
				return 357
			} else {
				return 367
			}
		}
	} else if lng < 53.493755 {
		if lng < 51.868578 {
			if tzpolygon.Poly[2259].Contains(lat, lng) {
				return 293
			}
			if tzpolygon.Poly[2260].Contains(lat, lng) {
				return 350
			} else {
				return 357
			}
		} else if lat < 53.688825 {
			if tzpolygon.Poly[2261].Contains(lat, lng) {
				return 293
			} else {
				return 357
			}
		} else if lng < 52.681167 {
			if tzpolygon.Poly[2262].Contains(lat, lng) {
				return 293
			}
			if tzpolygon.Poly[2263].Contains(lat, lng) {
				return 350
			} else {
				return 357
			}
		} else {
			if tzpolygon.Poly[2264].Contains(lat, lng) {
				return 293
			}
			if tzpolygon.Poly[2265].Contains(lat, lng) {
				return 293
			} else {
				return 350
			}
		}
	} else {
		if tzpolygon.Poly[2266].Contains(lat, lng) {
			return 350
		}
		if tzpolygon.Poly[2267].Contains(lat, lng) {
			return 350
		} else {
			return 293
		}
	}
}
