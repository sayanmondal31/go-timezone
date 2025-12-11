package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call35(lat, lng float64) int {
	if lng < 50.871335 {
		if lat < 61.067393 {
			if lat < 56.256925 {
				if tzpolygon.Poly[2268].Contains(lat, lng) {
					return 340
				} else {
					return 350
				}
			} else if lng < 45.549458 {
				return 350
			} else if lng < 48.210396 {
				if lat < 58.662159 {
					if lng < 46.879927 {
						if tzpolygon.Poly[2269].Contains(lat, lng) {
							return 340
						}
						if tzpolygon.Poly[2270].Contains(lat, lng) {
							return 340
						} else {
							return 350
						}
					} else if lat < 57.459542 {
						if tzpolygon.Poly[2271].Contains(lat, lng) {
							return 350
						} else {
							return 340
						}
					} else {
						if tzpolygon.Poly[2272].Contains(lat, lng) {
							return 350
						}
						if tzpolygon.Poly[2273].Contains(lat, lng) {
							return 350
						} else {
							return 340
						}
					}
				} else if lng < 46.879927 {
					if tzpolygon.Poly[2274].Contains(lat, lng) {
						return 340
					}
					if tzpolygon.Poly[2275].Contains(lat, lng) {
						return 340
					} else {
						return 350
					}
				} else if lat < 59.864776 {
					if tzpolygon.Poly[2276].Contains(lat, lng) {
						return 350
					} else {
						return 340
					}
				} else {
					if tzpolygon.Poly[2277].Contains(lat, lng) {
						return 340
					} else {
						return 350
					}
				}
			} else if lat < 58.662159 {
				if lng < 49.540866 {
					if tzpolygon.Poly[2278].Contains(lat, lng) {
						return 350
					} else {
						return 340
					}
				} else {
					if tzpolygon.Poly[2279].Contains(lat, lng) {
						return 350
					} else {
						return 340
					}
				}
			} else {
				if tzpolygon.Poly[2280].Contains(lat, lng) {
					return 340
				} else {
					return 350
				}
			}
		} else {
			return 350
		}
	} else if lat < 58.545842 {
		if lng < 53.098981 {
			if lng < 50.917326 {
				if lat < 56.201553 {
					if tzpolygon.Poly[2281].Contains(lat, lng) {
						return 350
					} else {
						return 340
					}
				} else if lat < 56.333988 {
					if tzpolygon.Poly[2282].Contains(lat, lng) {
						return 350
					} else {
						return 340
					}
				} else {
					if tzpolygon.Poly[2283].Contains(lat, lng) {
						return 350
					} else {
						return 340
					}
				}
			} else if lat < 56.994006 {
				if lng < 52.008154 {
					if lat < 56.218088 {
						if lng < 51.462740 {
							if tzpolygon.Poly[2284].Contains(lat, lng) {
								return 340
							}
							if tzpolygon.Poly[2285].Contains(lat, lng) {
								return 357
							}
							if tzpolygon.Poly[2286].Contains(lat, lng) {
								return 357
							}
							if tzpolygon.Poly[2287].Contains(lat, lng) {
								return 357
							} else {
								return 350
							}
						} else {
							if tzpolygon.Poly[2288].Contains(lat, lng) {
								return 340
							}
							if tzpolygon.Poly[2289].Contains(lat, lng) {
								return 350
							}
							if tzpolygon.Poly[2290].Contains(lat, lng) {
								return 350
							} else {
								return 357
							}
						}
					} else {
						if tzpolygon.Poly[2291].Contains(lat, lng) {
							return 357
						} else {
							return 340
						}
					}
				} else if lat < 56.218088 {
					if tzpolygon.Poly[2292].Contains(lat, lng) {
						return 350
					}
					if tzpolygon.Poly[2293].Contains(lat, lng) {
						return 350
					} else {
						return 357
					}
				} else {
					if tzpolygon.Poly[2294].Contains(lat, lng) {
						return 350
					} else {
						return 357
					}
				}
			} else {
				if tzpolygon.Poly[2295].Contains(lat, lng) {
					return 357
				} else {
					return 340
				}
			}
		} else if lat < 56.276134 {
			if lng < 61.528103 {
				if lng < 57.313542 {
					if lng < 55.206261 {
						if lng < 54.152621 {
							if lng < 53.625801 {
								if tzpolygon.Poly[2296].Contains(lat, lng) {
									return 350
								} else {
									return 357
								}
							} else {
								if tzpolygon.Poly[2297].Contains(lat, lng) {
									return 350
								}
								if tzpolygon.Poly[2298].Contains(lat, lng) {
									return 357
								} else {
									return 293
								}
							}
						} else {
							if tzpolygon.Poly[2299].Contains(lat, lng) {
								return 350
							}
							if tzpolygon.Poly[2300].Contains(lat, lng) {
								return 357
							} else {
								return 293
							}
						}
					} else {
						return 293
					}
				} else {
					return 293
				}
			} else {
				return 293
			}
		} else if lng < 61.528103 {
			if lng < 57.313542 {
				if lng < 55.206261 {
					if lat < 57.410988 {
						if tzpolygon.Poly[2301].Contains(lat, lng) {
							return 293
						}
						if tzpolygon.Poly[2302].Contains(lat, lng) {
							return 350
						} else {
							return 357
						}
					} else {
						if tzpolygon.Poly[2303].Contains(lat, lng) {
							return 293
						}
						if tzpolygon.Poly[2304].Contains(lat, lng) {
							return 340
						} else {
							return 357
						}
					}
				} else {
					return 293
				}
			} else {
				return 293
			}
		} else {
			return 293
		}
	} else if lng < 60.414280 {
		if lat < 66.074501 {
			if lng < 55.642808 {
				if lat < 62.310171 {
					if lng < 53.257071 {
						if tzpolygon.Poly[2305].Contains(lat, lng) {
							return 293
						}
						if tzpolygon.Poly[2306].Contains(lat, lng) {
							return 293
						}
						if tzpolygon.Poly[2307].Contains(lat, lng) {
							return 340
						} else {
							return 350
						}
					} else {
						if tzpolygon.Poly[2308].Contains(lat, lng) {
							return 340
						}
						if tzpolygon.Poly[2309].Contains(lat, lng) {
							return 340
						}
						if tzpolygon.Poly[2310].Contains(lat, lng) {
							return 350
						} else {
							return 293
						}
					}
				} else {
					return 350
				}
			} else if lat < 62.310171 {
				if tzpolygon.Poly[2311].Contains(lat, lng) {
					return 350
				} else {
					return 293
				}
			} else {
				if tzpolygon.Poly[2312].Contains(lat, lng) {
					return 293
				} else {
					return 350
				}
			}
		} else {
			return 350
		}
	} else if lat < 66.074501 {
		if tzpolygon.Poly[2313].Contains(lat, lng) {
			return 350
		} else {
			return 293
		}
	} else if lng < 65.185752 {
		if tzpolygon.Poly[2314].Contains(lat, lng) {
			return 293
		}
		if tzpolygon.Poly[2315].Contains(lat, lng) {
			return 293
		}
		if tzpolygon.Poly[2316].Contains(lat, lng) {
			return 293
		} else {
			return 350
		}
	} else {
		if tzpolygon.Poly[2317].Contains(lat, lng) {
			return 350
		}
		if tzpolygon.Poly[2318].Contains(lat, lng) {
			return 350
		} else {
			return 293
		}
	}
}
