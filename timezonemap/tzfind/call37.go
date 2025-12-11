package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call37(lat, lng float64) int {
	if lat < 33.934308 {
		if lng < 74.729730 {
			if lat < 31.090648 {
				if tzpolygon.Poly[2393].Contains(lat, lng) {
					return 251
				}
				if tzpolygon.Poly[2394].Contains(lat, lng) {
					return 251
				} else {
					return 248
				}
			} else if lng < 72.632080 {
				return 248
			} else if lat < 32.512478 {
				if tzpolygon.Poly[2395].Contains(lat, lng) {
					return 251
				}
				if tzpolygon.Poly[2396].Contains(lat, lng) {
					return 251
				} else {
					return 248
				}
			} else {
				if tzpolygon.Poly[2397].Contains(lat, lng) {
					return 251
				} else {
					return 248
				}
			}
		} else if lat < 31.090648 {
			return 251
		} else if lng < 76.827381 {
			if tzpolygon.Poly[2398].Contains(lat, lng) {
				return 248
			} else {
				return 251
			}
		} else if lat < 32.512478 {
			if tzpolygon.Poly[2399].Contains(lat, lng) {
				return 276
			} else {
				return 251
			}
		} else {
			if tzpolygon.Poly[2400].Contains(lat, lng) {
				return 276
			}
			if tzpolygon.Poly[2401].Contains(lat, lng) {
				return 276
			} else {
				return 251
			}
		}
	} else if lng < 74.729730 {
		if lat < 36.777969 {
			if lng < 72.632080 {
				if lat < 35.356138 {
					if tzpolygon.Poly[2402].Contains(lat, lng) {
						return 246
					} else {
						return 248
					}
				} else if lng < 71.583255 {
					if tzpolygon.Poly[2403].Contains(lat, lng) {
						return 235
					}
					if tzpolygon.Poly[2404].Contains(lat, lng) {
						return 248
					}
					if tzpolygon.Poly[2405].Contains(lat, lng) {
						return 248
					} else {
						return 246
					}
				} else {
					if tzpolygon.Poly[2406].Contains(lat, lng) {
						return 235
					}
					if tzpolygon.Poly[2407].Contains(lat, lng) {
						return 248
					} else {
						return 246
					}
				}
			} else {
				if tzpolygon.Poly[2408].Contains(lat, lng) {
					return 251
				} else {
					return 248
				}
			}
		} else if lng < 72.632080 {
			if lat < 38.199799 {
				if tzpolygon.Poly[2409].Contains(lat, lng) {
					return 235
				}
				if tzpolygon.Poly[2410].Contains(lat, lng) {
					return 248
				} else {
					return 246
				}
			} else if lng < 71.583255 {
				if tzpolygon.Poly[2411].Contains(lat, lng) {
					return 226
				}
				if tzpolygon.Poly[2412].Contains(lat, lng) {
					return 246
				} else {
					return 235
				}
			} else {
				if tzpolygon.Poly[2413].Contains(lat, lng) {
					return 235
				} else {
					return 226
				}
			}
		} else if lat < 38.199799 {
			if lng < 73.680905 {
				if tzpolygon.Poly[2414].Contains(lat, lng) {
					return 235
				}
				if tzpolygon.Poly[2415].Contains(lat, lng) {
					return 235
				}
				if tzpolygon.Poly[2416].Contains(lat, lng) {
					return 248
				} else {
					return 246
				}
			} else if lat < 37.488884 {
				if lng < 74.205318 {
					if tzpolygon.Poly[2417].Contains(lat, lng) {
						return 235
					}
					if tzpolygon.Poly[2418].Contains(lat, lng) {
						return 248
					} else {
						return 246
					}
				} else if lat < 37.133426 {
					if tzpolygon.Poly[2419].Contains(lat, lng) {
						return 248
					}
					if tzpolygon.Poly[2420].Contains(lat, lng) {
						return 276
					}
					if tzpolygon.Poly[2421].Contains(lat, lng) {
						return 287
					} else {
						return 246
					}
				} else {
					if tzpolygon.Poly[2422].Contains(lat, lng) {
						return 235
					}
					if tzpolygon.Poly[2423].Contains(lat, lng) {
						return 276
					}
					if tzpolygon.Poly[2424].Contains(lat, lng) {
						return 287
					} else {
						return 246
					}
				}
			} else {
				return 235
			}
		} else if lng < 73.680905 {
			if tzpolygon.Poly[2425].Contains(lat, lng) {
				return 226
			}
			if tzpolygon.Poly[2426].Contains(lat, lng) {
				return 276
			}
			if tzpolygon.Poly[2427].Contains(lat, lng) {
				return 287
			} else {
				return 235
			}
		} else if lat < 38.910714 {
			if tzpolygon.Poly[2428].Contains(lat, lng) {
				return 276
			}
			if tzpolygon.Poly[2429].Contains(lat, lng) {
				return 287
			} else {
				return 235
			}
		} else {
			if tzpolygon.Poly[2430].Contains(lat, lng) {
				return 226
			}
			if tzpolygon.Poly[2431].Contains(lat, lng) {
				return 235
			}
			if tzpolygon.Poly[2432].Contains(lat, lng) {
				return 287
			} else {
				return 276
			}
		}
	} else if lat < 36.777969 {
		if lng < 76.827381 {
			if lat < 35.356138 {
				if tzpolygon.Poly[2433].Contains(lat, lng) {
					return 251
				} else {
					return 248
				}
			} else if lng < 75.778556 {
				if tzpolygon.Poly[2434].Contains(lat, lng) {
					return 276
				}
				if tzpolygon.Poly[2435].Contains(lat, lng) {
					return 287
				} else {
					return 248
				}
			} else if lat < 36.067053 {
				if tzpolygon.Poly[2436].Contains(lat, lng) {
					return 251
				}
				if tzpolygon.Poly[2437].Contains(lat, lng) {
					return 276
				}
				if tzpolygon.Poly[2438].Contains(lat, lng) {
					return 287
				} else {
					return 248
				}
			} else {
				if tzpolygon.Poly[2439].Contains(lat, lng) {
					return 248
				}
				if tzpolygon.Poly[2440].Contains(lat, lng) {
					return 287
				} else {
					return 276
				}
			}
		} else if lat < 35.356138 {
			if lng < 77.876206 {
				if tzpolygon.Poly[2441].Contains(lat, lng) {
					return 248
				} else {
					return 251
				}
			} else if lat < 34.645223 {
				if tzpolygon.Poly[2442].Contains(lat, lng) {
					return 276
				}
				if tzpolygon.Poly[2443].Contains(lat, lng) {
					return 276
				}
				if tzpolygon.Poly[2444].Contains(lat, lng) {
					return 287
				} else {
					return 251
				}
			} else {
				if tzpolygon.Poly[2445].Contains(lat, lng) {
					return 276
				}
				if tzpolygon.Poly[2446].Contains(lat, lng) {
					return 287
				} else {
					return 251
				}
			}
		} else if lng < 77.876206 {
			if tzpolygon.Poly[2447].Contains(lat, lng) {
				return 248
			}
			if tzpolygon.Poly[2448].Contains(lat, lng) {
				return 276
			}
			if tzpolygon.Poly[2449].Contains(lat, lng) {
				return 287
			} else {
				return 251
			}
		} else {
			if tzpolygon.Poly[2450].Contains(lat, lng) {
				return 251
			}
			if tzpolygon.Poly[2451].Contains(lat, lng) {
				return 287
			} else {
				return 276
			}
		}
	} else if lng < 76.827381 {
		if lat < 38.199799 {
			if lng < 75.778556 {
				if lat < 37.488884 {
					if lng < 75.254143 {
						if lat < 37.133426 {
							if tzpolygon.Poly[2452].Contains(lat, lng) {
								return 276
							}
							if tzpolygon.Poly[2453].Contains(lat, lng) {
								return 287
							} else {
								return 248
							}
						} else {
							if tzpolygon.Poly[2454].Contains(lat, lng) {
								return 235
							}
							if tzpolygon.Poly[2455].Contains(lat, lng) {
								return 246
							}
							if tzpolygon.Poly[2456].Contains(lat, lng) {
								return 287
							} else {
								return 276
							}
						}
					} else {
						if tzpolygon.Poly[2457].Contains(lat, lng) {
							return 248
						}
						if tzpolygon.Poly[2458].Contains(lat, lng) {
							return 287
						} else {
							return 276
						}
					}
				} else {
					if tzpolygon.Poly[2459].Contains(lat, lng) {
						return 276
					}
					if tzpolygon.Poly[2460].Contains(lat, lng) {
						return 287
					} else {
						return 235
					}
				}
			} else {
				if tzpolygon.Poly[2461].Contains(lat, lng) {
					return 287
				} else {
					return 276
				}
			}
		} else {
			if tzpolygon.Poly[2462].Contains(lat, lng) {
				return 235
			}
			if tzpolygon.Poly[2463].Contains(lat, lng) {
				return 287
			} else {
				return 276
			}
		}
	} else {
		if tzpolygon.Poly[2464].Contains(lat, lng) {
			return 287
		} else {
			return 276
		}
	}
}
