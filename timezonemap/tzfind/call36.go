package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call36(lat, lng float64) int {
	if lng < 56.744109 {
		if lat < 51.247608 {
			if lng < 50.034781 {
				if lat < 45.187282 {
					if lng < 48.975853 {
						return 216
					} else {
						return 350
					}
				} else if lng < 45.131181 {
					if lat < 48.217445 {
						if tzpolygon.Poly[2319].Contains(lat, lng) {
							return 373
						}
						if tzpolygon.Poly[2320].Contains(lat, lng) {
							return 373
						} else {
							return 350
						}
					} else if lng < 42.679380 {
						if lat < 49.732527 {
							if tzpolygon.Poly[2321].Contains(lat, lng) {
								return 373
							}
							if tzpolygon.Poly[2322].Contains(lat, lng) {
								return 373
							}
							if tzpolygon.Poly[2323].Contains(lat, lng) {
								return 373
							} else {
								return 350
							}
						} else {
							if tzpolygon.Poly[2324].Contains(lat, lng) {
								return 373
							} else {
								return 350
							}
						}
					} else if lat < 49.732527 {
						if tzpolygon.Poly[2325].Contains(lat, lng) {
							return 320
						}
						if tzpolygon.Poly[2326].Contains(lat, lng) {
							return 350
						}
						if tzpolygon.Poly[2327].Contains(lat, lng) {
							return 350
						}
						if tzpolygon.Poly[2328].Contains(lat, lng) {
							return 350
						}
						if tzpolygon.Poly[2329].Contains(lat, lng) {
							return 350
						} else {
							return 373
						}
					} else {
						if tzpolygon.Poly[2330].Contains(lat, lng) {
							return 350
						}
						if tzpolygon.Poly[2331].Contains(lat, lng) {
							return 350
						}
						if tzpolygon.Poly[2332].Contains(lat, lng) {
							return 360
						} else {
							return 373
						}
					}
				} else if lat < 48.217445 {
					if lng < 47.582981 {
						if lat < 46.702364 {
							if tzpolygon.Poly[2333].Contains(lat, lng) {
								return 320
							} else {
								return 350
							}
						} else {
							if tzpolygon.Poly[2334].Contains(lat, lng) {
								return 219
							}
							if tzpolygon.Poly[2335].Contains(lat, lng) {
								return 265
							}
							if tzpolygon.Poly[2336].Contains(lat, lng) {
								return 350
							} else {
								return 320
							}
						}
					} else if lat < 46.702364 {
						if tzpolygon.Poly[2337].Contains(lat, lng) {
							return 219
						}
						if tzpolygon.Poly[2338].Contains(lat, lng) {
							return 350
						} else {
							return 320
						}
					} else {
						if tzpolygon.Poly[2339].Contains(lat, lng) {
							return 265
						}
						if tzpolygon.Poly[2340].Contains(lat, lng) {
							return 320
						} else {
							return 219
						}
					}
				} else if lng < 47.582981 {
					if lat < 49.732527 {
						if lng < 46.357081 {
							if tzpolygon.Poly[2341].Contains(lat, lng) {
								return 350
							}
							if tzpolygon.Poly[2342].Contains(lat, lng) {
								return 373
							} else {
								return 320
							}
						} else {
							if tzpolygon.Poly[2343].Contains(lat, lng) {
								return 219
							}
							if tzpolygon.Poly[2344].Contains(lat, lng) {
								return 320
							}
							if tzpolygon.Poly[2345].Contains(lat, lng) {
								return 373
							} else {
								return 265
							}
						}
					} else if lng < 46.357081 {
						if tzpolygon.Poly[2346].Contains(lat, lng) {
							return 373
						} else {
							return 360
						}
					} else {
						if tzpolygon.Poly[2347].Contains(lat, lng) {
							return 265
						}
						if tzpolygon.Poly[2348].Contains(lat, lng) {
							return 360
						} else {
							return 373
						}
					}
				} else {
					if tzpolygon.Poly[2349].Contains(lat, lng) {
						return 360
					} else {
						return 265
					}
				}
			} else if lat < 45.170128 {
				if tzpolygon.Poly[2350].Contains(lat, lng) {
					return 273
				} else {
					return 216
				}
			} else if lat < 46.520131 {
				if lng < 50.438264 {
					if lat < 45.694299 {
						return 216
					} else {
						return 219
					}
				} else if lng < 55.487919 {
					if tzpolygon.Poly[2351].Contains(lat, lng) {
						return 219
					} else {
						return 216
					}
				} else {
					if tzpolygon.Poly[2352].Contains(lat, lng) {
						return 217
					}
					if tzpolygon.Poly[2353].Contains(lat, lng) {
						return 219
					} else {
						return 216
					}
				}
			} else if lng < 53.389445 {
				if tzpolygon.Poly[2354].Contains(lat, lng) {
					return 265
				} else {
					return 219
				}
			} else if lat < 48.883870 {
				if tzpolygon.Poly[2355].Contains(lat, lng) {
					return 219
				} else {
					return 217
				}
			} else if lng < 55.066777 {
				if lat < 50.065739 {
					if tzpolygon.Poly[2356].Contains(lat, lng) {
						return 219
					}
					if tzpolygon.Poly[2357].Contains(lat, lng) {
						return 265
					}
					if tzpolygon.Poly[2358].Contains(lat, lng) {
						return 265
					} else {
						return 217
					}
				} else if lng < 54.228111 {
					if tzpolygon.Poly[2359].Contains(lat, lng) {
						return 293
					} else {
						return 265
					}
				} else {
					if tzpolygon.Poly[2360].Contains(lat, lng) {
						return 217
					}
					if tzpolygon.Poly[2361].Contains(lat, lng) {
						return 265
					} else {
						return 293
					}
				}
			} else {
				if tzpolygon.Poly[2362].Contains(lat, lng) {
					return 293
				} else {
					return 217
				}
			}
		} else {
			return call34(lat, lng)
		}
	} else if lat < 47.827727 {
		if lng < 61.924863 {
			if tzpolygon.Poly[2363].Contains(lat, lng) {
				return 217
			}
			if tzpolygon.Poly[2364].Contains(lat, lng) {
				return 273
			} else {
				return 271
			}
		} else if lng < 65.941044 {
			if tzpolygon.Poly[2365].Contains(lat, lng) {
				return 213
			}
			if tzpolygon.Poly[2366].Contains(lat, lng) {
				return 217
			}
			if tzpolygon.Poly[2367].Contains(lat, lng) {
				return 273
			}
			if tzpolygon.Poly[2368].Contains(lat, lng) {
				return 273
			} else {
				return 271
			}
		} else {
			if tzpolygon.Poly[2369].Contains(lat, lng) {
				return 271
			} else {
				return 213
			}
		}
	} else if lng < 63.350667 {
		if lat < 51.359587 {
			if lng < 60.047388 {
				if lat < 49.593657 {
					return 217
				} else if lng < 58.395748 {
					if tzpolygon.Poly[2370].Contains(lat, lng) {
						return 293
					}
					if tzpolygon.Poly[2371].Contains(lat, lng) {
						return 293
					} else {
						return 217
					}
				} else {
					if tzpolygon.Poly[2372].Contains(lat, lng) {
						return 293
					} else {
						return 217
					}
				}
			} else if lat < 49.593657 {
				if tzpolygon.Poly[2373].Contains(lat, lng) {
					return 270
				} else {
					return 217
				}
			} else if lng < 61.699027 {
				if tzpolygon.Poly[2374].Contains(lat, lng) {
					return 217
				}
				if tzpolygon.Poly[2375].Contains(lat, lng) {
					return 270
				} else {
					return 293
				}
			} else {
				if tzpolygon.Poly[2376].Contains(lat, lng) {
					return 217
				} else {
					return 270
				}
			}
		} else if lng < 60.047388 {
			if tzpolygon.Poly[2377].Contains(lat, lng) {
				return 270
			} else {
				return 293
			}
		} else if lat < 53.125516 {
			if lng < 61.699027 {
				if tzpolygon.Poly[2378].Contains(lat, lng) {
					return 270
				} else {
					return 293
				}
			} else {
				if tzpolygon.Poly[2379].Contains(lat, lng) {
					return 293
				} else {
					return 270
				}
			}
		} else if lng < 61.699027 {
			if lat < 54.008481 {
				if tzpolygon.Poly[2380].Contains(lat, lng) {
					return 270
				} else {
					return 293
				}
			} else {
				if tzpolygon.Poly[2381].Contains(lat, lng) {
					return 270
				}
				if tzpolygon.Poly[2382].Contains(lat, lng) {
					return 270
				} else {
					return 293
				}
			}
		} else {
			if tzpolygon.Poly[2383].Contains(lat, lng) {
				return 270
			} else {
				return 293
			}
		}
	} else if lat < 51.359587 {
		if lng < 66.653946 {
			if lat < 49.593657 {
				if tzpolygon.Poly[2384].Contains(lat, lng) {
					return 213
				}
				if tzpolygon.Poly[2385].Contains(lat, lng) {
					return 217
				} else {
					return 270
				}
			} else {
				if tzpolygon.Poly[2386].Contains(lat, lng) {
					return 213
				} else {
					return 270
				}
			}
		} else {
			if tzpolygon.Poly[2387].Contains(lat, lng) {
				return 270
			} else {
				return 213
			}
		}
	} else if lng < 66.653946 {
		if lat < 53.125516 {
			if tzpolygon.Poly[2388].Contains(lat, lng) {
				return 270
			} else {
				return 213
			}
		} else if lng < 65.002307 {
			if tzpolygon.Poly[2389].Contains(lat, lng) {
				return 293
			} else {
				return 270
			}
		} else {
			if tzpolygon.Poly[2390].Contains(lat, lng) {
				return 213
			}
			if tzpolygon.Poly[2391].Contains(lat, lng) {
				return 293
			} else {
				return 270
			}
		}
	} else {
		if tzpolygon.Poly[2392].Contains(lat, lng) {
			return 293
		} else {
			return 213
		}
	}
}
