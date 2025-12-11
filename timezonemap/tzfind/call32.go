package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call32(lat, lng float64) int {
	if lat < 37.380932 {
		if lng < 42.791612 {
			if lat < 31.979666 {
				if tzpolygon.Poly[2071].Contains(lat, lng) {
					return 220
				} else {
					return 272
				}
			} else if lat < 34.680299 {
				if tzpolygon.Poly[2072].Contains(lat, lng) {
					return 231
				} else {
					return 220
				}
			} else {
				if tzpolygon.Poly[2073].Contains(lat, lng) {
					return 220
				}
				if tzpolygon.Poly[2074].Contains(lat, lng) {
					return 336
				} else {
					return 231
				}
			}
		} else if lat < 32.813960 {
			if lng < 46.900321 {
				if tzpolygon.Poly[2075].Contains(lat, lng) {
					return 255
				}
				if tzpolygon.Poly[2076].Contains(lat, lng) {
					return 272
				}
				if tzpolygon.Poly[2077].Contains(lat, lng) {
					return 282
				} else {
					return 220
				}
			} else if lat < 30.530473 {
				if lng < 48.954676 {
					if lat < 29.388730 {
						if tzpolygon.Poly[2078].Contains(lat, lng) {
							return 272
						} else {
							return 255
						}
					} else {
						if tzpolygon.Poly[2079].Contains(lat, lng) {
							return 255
						}
						if tzpolygon.Poly[2080].Contains(lat, lng) {
							return 282
						} else {
							return 220
						}
					}
				} else {
					if tzpolygon.Poly[2081].Contains(lat, lng) {
						return 255
					}
					if tzpolygon.Poly[2082].Contains(lat, lng) {
						return 272
					} else {
						return 282
					}
				}
			} else {
				if tzpolygon.Poly[2083].Contains(lat, lng) {
					return 220
				} else {
					return 282
				}
			}
		} else if lng < 46.900321 {
			if lat < 35.097446 {
				if lng < 44.845967 {
					return 220
				} else if lat < 33.955703 {
					if tzpolygon.Poly[2084].Contains(lat, lng) {
						return 282
					} else {
						return 220
					}
				} else {
					if tzpolygon.Poly[2085].Contains(lat, lng) {
						return 282
					} else {
						return 220
					}
				}
			} else if lng < 44.845967 {
				if tzpolygon.Poly[2086].Contains(lat, lng) {
					return 282
				}
				if tzpolygon.Poly[2087].Contains(lat, lng) {
					return 282
				}
				if tzpolygon.Poly[2088].Contains(lat, lng) {
					return 336
				} else {
					return 220
				}
			} else if lat < 36.239189 {
				if tzpolygon.Poly[2089].Contains(lat, lng) {
					return 282
				} else {
					return 220
				}
			} else {
				if tzpolygon.Poly[2090].Contains(lat, lng) {
					return 220
				}
				if tzpolygon.Poly[2091].Contains(lat, lng) {
					return 220
				} else {
					return 282
				}
			}
		} else {
			return 282
		}
	} else if lng < 50.322893 {
		if lat < 40.669330 {
			if lng < 45.275237 {
				if lng < 42.751408 {
					return 336
				} else if lat < 39.025131 {
					if tzpolygon.Poly[2092].Contains(lat, lng) {
						return 336
					} else {
						return 282
					}
				} else if lng < 44.013323 {
					if tzpolygon.Poly[2093].Contains(lat, lng) {
						return 294
					} else {
						return 336
					}
				} else if lat < 39.847231 {
					if lng < 44.644280 {
						if tzpolygon.Poly[2094].Contains(lat, lng) {
							return 282
						}
						if tzpolygon.Poly[2095].Contains(lat, lng) {
							return 294
						} else {
							return 336
						}
					} else {
						if tzpolygon.Poly[2096].Contains(lat, lng) {
							return 282
						}
						if tzpolygon.Poly[2097].Contains(lat, lng) {
							return 294
						}
						if tzpolygon.Poly[2098].Contains(lat, lng) {
							return 336
						} else {
							return 222
						}
					}
				} else {
					if tzpolygon.Poly[2099].Contains(lat, lng) {
						return 336
					} else {
						return 294
					}
				}
			} else if lng < 47.799065 {
				if lat < 39.025131 {
					if tzpolygon.Poly[2100].Contains(lat, lng) {
						return 222
					}
					if tzpolygon.Poly[2101].Contains(lat, lng) {
						return 222
					}
					if tzpolygon.Poly[2102].Contains(lat, lng) {
						return 294
					} else {
						return 282
					}
				} else if lng < 46.537151 {
					if lat < 39.847231 {
						if lng < 45.906194 {
							if tzpolygon.Poly[2103].Contains(lat, lng) {
								return 282
							}
							if tzpolygon.Poly[2104].Contains(lat, lng) {
								return 294
							} else {
								return 222
							}
						} else {
							if tzpolygon.Poly[2105].Contains(lat, lng) {
								return 294
							} else {
								return 222
							}
						}
					} else {
						if tzpolygon.Poly[2106].Contains(lat, lng) {
							return 222
						} else {
							return 294
						}
					}
				} else {
					if tzpolygon.Poly[2107].Contains(lat, lng) {
						return 282
					}
					if tzpolygon.Poly[2108].Contains(lat, lng) {
						return 294
					}
					if tzpolygon.Poly[2109].Contains(lat, lng) {
						return 294
					}
					if tzpolygon.Poly[2110].Contains(lat, lng) {
						return 294
					} else {
						return 222
					}
				}
			} else {
				if tzpolygon.Poly[2111].Contains(lat, lng) {
					return 222
				} else {
					return 282
				}
			}
		} else if lng < 45.148935 {
			if lng < 42.688258 {
				if lat < 42.127880 {
					if tzpolygon.Poly[2112].Contains(lat, lng) {
						return 281
					} else {
						return 336
					}
				} else {
					if tzpolygon.Poly[2113].Contains(lat, lng) {
						return 350
					} else {
						return 281
					}
				}
			} else if lat < 42.127880 {
				if lng < 43.918596 {
					if tzpolygon.Poly[2114].Contains(lat, lng) {
						return 294
					}
					if tzpolygon.Poly[2115].Contains(lat, lng) {
						return 336
					} else {
						return 281
					}
				} else {
					if tzpolygon.Poly[2116].Contains(lat, lng) {
						return 222
					}
					if tzpolygon.Poly[2117].Contains(lat, lng) {
						return 222
					}
					if tzpolygon.Poly[2118].Contains(lat, lng) {
						return 222
					}
					if tzpolygon.Poly[2119].Contains(lat, lng) {
						return 281
					} else {
						return 294
					}
				}
			} else {
				if tzpolygon.Poly[2120].Contains(lat, lng) {
					return 350
				} else {
					return 281
				}
			}
		} else if lng < 47.609613 {
			if lat < 42.127880 {
				if lng < 46.379274 {
					if lat < 41.398605 {
						if tzpolygon.Poly[2121].Contains(lat, lng) {
							return 281
						}
						if tzpolygon.Poly[2122].Contains(lat, lng) {
							return 281
						}
						if tzpolygon.Poly[2123].Contains(lat, lng) {
							return 294
						}
						if tzpolygon.Poly[2124].Contains(lat, lng) {
							return 294
						} else {
							return 222
						}
					} else {
						if tzpolygon.Poly[2125].Contains(lat, lng) {
							return 222
						}
						if tzpolygon.Poly[2126].Contains(lat, lng) {
							return 222
						}
						if tzpolygon.Poly[2127].Contains(lat, lng) {
							return 350
						} else {
							return 281
						}
					}
				} else if lat < 41.398605 {
					if tzpolygon.Poly[2128].Contains(lat, lng) {
						return 281
					}
					if tzpolygon.Poly[2129].Contains(lat, lng) {
						return 350
					} else {
						return 222
					}
				} else {
					if tzpolygon.Poly[2130].Contains(lat, lng) {
						return 281
					}
					if tzpolygon.Poly[2131].Contains(lat, lng) {
						return 281
					}
					if tzpolygon.Poly[2132].Contains(lat, lng) {
						return 350
					} else {
						return 222
					}
				}
			} else {
				if tzpolygon.Poly[2133].Contains(lat, lng) {
					return 281
				} else {
					return 350
				}
			}
		} else {
			if tzpolygon.Poly[2134].Contains(lat, lng) {
				return 222
			} else {
				return 350
			}
		}
	} else if lat < 42.071394 {
		return 216
	} else {
		return 222
	}
}
