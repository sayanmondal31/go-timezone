package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call38(lat, lng float64) int {
	if lng < 80.227684 {
		if lat < 45.885615 {
			if lng < 76.683710 {
				if lat < 42.753622 {
					if lng < 74.911723 {
						if lat < 41.187625 {
							if lng < 74.025729 {
								if tzpolygon.Poly[2465].Contains(lat, lng) {
									return 276
								}
								if tzpolygon.Poly[2466].Contains(lat, lng) {
									return 287
								} else {
									return 226
								}
							} else {
								if tzpolygon.Poly[2467].Contains(lat, lng) {
									return 276
								}
								if tzpolygon.Poly[2468].Contains(lat, lng) {
									return 287
								} else {
									return 226
								}
							}
						} else {
							if tzpolygon.Poly[2469].Contains(lat, lng) {
								return 213
							} else {
								return 226
							}
						}
					} else if lat < 41.187625 {
						if lng < 75.797716 {
							if tzpolygon.Poly[2470].Contains(lat, lng) {
								return 276
							}
							if tzpolygon.Poly[2471].Contains(lat, lng) {
								return 287
							} else {
								return 226
							}
						} else {
							if tzpolygon.Poly[2472].Contains(lat, lng) {
								return 276
							}
							if tzpolygon.Poly[2473].Contains(lat, lng) {
								return 287
							} else {
								return 226
							}
						}
					} else {
						return 226
					}
				} else {
					if tzpolygon.Poly[2474].Contains(lat, lng) {
						return 226
					} else {
						return 213
					}
				}
			} else if lat < 42.753622 {
				if lng < 78.455697 {
					if lat < 41.187625 {
						if tzpolygon.Poly[2475].Contains(lat, lng) {
							return 226
						}
						if tzpolygon.Poly[2476].Contains(lat, lng) {
							return 287
						} else {
							return 276
						}
					} else {
						if tzpolygon.Poly[2477].Contains(lat, lng) {
							return 276
						}
						if tzpolygon.Poly[2478].Contains(lat, lng) {
							return 287
						} else {
							return 226
						}
					}
				} else if lat < 41.187625 {
					if tzpolygon.Poly[2479].Contains(lat, lng) {
						return 287
					} else {
						return 276
					}
				} else if lng < 79.341690 {
					if tzpolygon.Poly[2480].Contains(lat, lng) {
						return 213
					}
					if tzpolygon.Poly[2481].Contains(lat, lng) {
						return 276
					}
					if tzpolygon.Poly[2482].Contains(lat, lng) {
						return 287
					} else {
						return 226
					}
				} else if lat < 41.970624 {
					if tzpolygon.Poly[2483].Contains(lat, lng) {
						return 226
					}
					if tzpolygon.Poly[2484].Contains(lat, lng) {
						return 287
					} else {
						return 276
					}
				} else if lng < 79.784687 {
					if tzpolygon.Poly[2485].Contains(lat, lng) {
						return 213
					} else {
						return 226
					}
				} else if lat < 42.362123 {
					if tzpolygon.Poly[2486].Contains(lat, lng) {
						return 213
					}
					if tzpolygon.Poly[2487].Contains(lat, lng) {
						return 276
					}
					if tzpolygon.Poly[2488].Contains(lat, lng) {
						return 287
					} else {
						return 226
					}
				} else {
					if tzpolygon.Poly[2489].Contains(lat, lng) {
						return 226
					}
					if tzpolygon.Poly[2490].Contains(lat, lng) {
						return 276
					}
					if tzpolygon.Poly[2491].Contains(lat, lng) {
						return 276
					}
					if tzpolygon.Poly[2492].Contains(lat, lng) {
						return 287
					}
					if tzpolygon.Poly[2493].Contains(lat, lng) {
						return 287
					} else {
						return 213
					}
				}
			} else if lng < 78.455697 {
				if tzpolygon.Poly[2494].Contains(lat, lng) {
					return 226
				} else {
					return 213
				}
			} else {
				if tzpolygon.Poly[2495].Contains(lat, lng) {
					return 226
				}
				if tzpolygon.Poly[2496].Contains(lat, lng) {
					return 276
				}
				if tzpolygon.Poly[2497].Contains(lat, lng) {
					return 287
				} else {
					return 213
				}
			}
		} else {
			if tzpolygon.Poly[2498].Contains(lat, lng) {
				return 224
			} else {
				return 213
			}
		}
	} else if lat < 45.885615 {
		if lng < 83.771658 {
			if lat < 42.753622 {
				if tzpolygon.Poly[2499].Contains(lat, lng) {
					return 213
				}
				if tzpolygon.Poly[2500].Contains(lat, lng) {
					return 213
				}
				if tzpolygon.Poly[2501].Contains(lat, lng) {
					return 213
				}
				if tzpolygon.Poly[2502].Contains(lat, lng) {
					return 226
				}
				if tzpolygon.Poly[2503].Contains(lat, lng) {
					return 287
				} else {
					return 276
				}
			} else if lng < 81.999671 {
				if lat < 44.319618 {
					if lng < 81.113677 {
						if lat < 43.536620 {
							if tzpolygon.Poly[2504].Contains(lat, lng) {
								return 276
							}
							if tzpolygon.Poly[2505].Contains(lat, lng) {
								return 287
							} else {
								return 213
							}
						} else {
							if tzpolygon.Poly[2506].Contains(lat, lng) {
								return 276
							}
							if tzpolygon.Poly[2507].Contains(lat, lng) {
								return 287
							} else {
								return 213
							}
						}
					} else {
						if tzpolygon.Poly[2508].Contains(lat, lng) {
							return 287
						} else {
							return 276
						}
					}
				} else if lng < 81.113677 {
					if tzpolygon.Poly[2509].Contains(lat, lng) {
						return 276
					}
					if tzpolygon.Poly[2510].Contains(lat, lng) {
						return 287
					} else {
						return 213
					}
				} else {
					if tzpolygon.Poly[2511].Contains(lat, lng) {
						return 276
					}
					if tzpolygon.Poly[2512].Contains(lat, lng) {
						return 287
					} else {
						return 213
					}
				}
			} else {
				if tzpolygon.Poly[2513].Contains(lat, lng) {
					return 213
				}
				if tzpolygon.Poly[2514].Contains(lat, lng) {
					return 287
				} else {
					return 276
				}
			}
		} else {
			if tzpolygon.Poly[2515].Contains(lat, lng) {
				return 287
			} else {
				return 276
			}
		}
	} else if lng < 83.771658 {
		if lat < 49.017607 {
			if tzpolygon.Poly[2516].Contains(lat, lng) {
				return 276
			}
			if tzpolygon.Poly[2517].Contains(lat, lng) {
				return 287
			} else {
				return 213
			}
		} else if lng < 81.999671 {
			if tzpolygon.Poly[2518].Contains(lat, lng) {
				return 224
			} else {
				return 213
			}
		} else {
			if tzpolygon.Poly[2519].Contains(lat, lng) {
				return 224
			} else {
				return 213
			}
		}
	} else if lat < 49.017607 {
		if lng < 85.543645 {
			if lat < 47.451611 {
				if lng < 84.657652 {
					if tzpolygon.Poly[2520].Contains(lat, lng) {
						return 276
					}
					if tzpolygon.Poly[2521].Contains(lat, lng) {
						return 287
					} else {
						return 213
					}
				} else {
					if tzpolygon.Poly[2522].Contains(lat, lng) {
						return 276
					}
					if tzpolygon.Poly[2523].Contains(lat, lng) {
						return 287
					} else {
						return 213
					}
				}
			} else {
				if tzpolygon.Poly[2524].Contains(lat, lng) {
					return 276
				}
				if tzpolygon.Poly[2525].Contains(lat, lng) {
					return 287
				} else {
					return 213
				}
			}
		} else if lat < 47.451611 {
			if tzpolygon.Poly[2526].Contains(lat, lng) {
				return 213
			}
			if tzpolygon.Poly[2527].Contains(lat, lng) {
				return 287
			} else {
				return 276
			}
		} else {
			if tzpolygon.Poly[2528].Contains(lat, lng) {
				return 276
			}
			if tzpolygon.Poly[2529].Contains(lat, lng) {
				return 287
			} else {
				return 213
			}
		}
	} else if lng < 85.543645 {
		if tzpolygon.Poly[2530].Contains(lat, lng) {
			return 224
		} else {
			return 213
		}
	} else if lat < 50.583604 {
		if lng < 86.429638 {
			if tzpolygon.Poly[2531].Contains(lat, lng) {
				return 224
			} else {
				return 213
			}
		} else {
			if tzpolygon.Poly[2532].Contains(lat, lng) {
				return 224
			}
			if tzpolygon.Poly[2533].Contains(lat, lng) {
				return 276
			}
			if tzpolygon.Poly[2534].Contains(lat, lng) {
				return 287
			} else {
				return 213
			}
		}
	} else {
		return 224
	}
}
