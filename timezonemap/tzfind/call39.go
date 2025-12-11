package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call39(lat, lng float64) int {
	if lng < 98.940959 {
		if lat < 40.765989 {
			if tzpolygon.Poly[2535].Contains(lat, lng) {
				return 276
			} else {
				return 287
			}
		} else if lng < 93.128295 {
			if lat < 46.457794 {
				if lng < 90.221964 {
					if tzpolygon.Poly[2536].Contains(lat, lng) {
						return 287
					} else {
						return 276
					}
				} else if lat < 43.611892 {
					if tzpolygon.Poly[2537].Contains(lat, lng) {
						return 287
					} else {
						return 276
					}
				} else if lng < 91.675130 {
					if tzpolygon.Poly[2538].Contains(lat, lng) {
						return 241
					}
					if tzpolygon.Poly[2539].Contains(lat, lng) {
						return 287
					} else {
						return 276
					}
				} else {
					if tzpolygon.Poly[2540].Contains(lat, lng) {
						return 276
					}
					if tzpolygon.Poly[2541].Contains(lat, lng) {
						return 287
					} else {
						return 241
					}
				}
			} else if lng < 90.221964 {
				if lat < 49.303697 {
					if lng < 88.768798 {
						if lat < 47.880746 {
							if tzpolygon.Poly[2542].Contains(lat, lng) {
								return 287
							} else {
								return 276
							}
						} else if lng < 88.042215 {
							if lat < 48.592222 {
								if tzpolygon.Poly[2543].Contains(lat, lng) {
									return 241
								}
								if tzpolygon.Poly[2544].Contains(lat, lng) {
									return 287
								} else {
									return 276
								}
							} else if lng < 87.678923 {
								if tzpolygon.Poly[2545].Contains(lat, lng) {
									return 224
								}
								if tzpolygon.Poly[2546].Contains(lat, lng) {
									return 276
								} else {
									return 287
								}
							} else {
								if tzpolygon.Poly[2547].Contains(lat, lng) {
									return 224
								}
								if tzpolygon.Poly[2548].Contains(lat, lng) {
									return 276
								}
								if tzpolygon.Poly[2549].Contains(lat, lng) {
									return 287
								} else {
									return 241
								}
							}
						} else {
							if tzpolygon.Poly[2550].Contains(lat, lng) {
								return 224
							}
							if tzpolygon.Poly[2551].Contains(lat, lng) {
								return 276
							}
							if tzpolygon.Poly[2552].Contains(lat, lng) {
								return 276
							}
							if tzpolygon.Poly[2553].Contains(lat, lng) {
								return 287
							}
							if tzpolygon.Poly[2554].Contains(lat, lng) {
								return 287
							} else {
								return 241
							}
						}
					} else {
						if tzpolygon.Poly[2555].Contains(lat, lng) {
							return 241
						}
						if tzpolygon.Poly[2556].Contains(lat, lng) {
							return 276
						} else {
							return 287
						}
					}
				} else if lng < 88.768798 {
					if tzpolygon.Poly[2557].Contains(lat, lng) {
						return 241
					}
					if tzpolygon.Poly[2558].Contains(lat, lng) {
						return 252
					} else {
						return 224
					}
				} else if lat < 50.726649 {
					if lng < 89.495381 {
						if tzpolygon.Poly[2559].Contains(lat, lng) {
							return 241
						}
						if tzpolygon.Poly[2560].Contains(lat, lng) {
							return 252
						} else {
							return 224
						}
					} else {
						if tzpolygon.Poly[2561].Contains(lat, lng) {
							return 241
						}
						if tzpolygon.Poly[2562].Contains(lat, lng) {
							return 252
						} else {
							return 224
						}
					}
				} else {
					if tzpolygon.Poly[2563].Contains(lat, lng) {
						return 224
					} else {
						return 252
					}
				}
			} else if lat < 49.303697 {
				if tzpolygon.Poly[2564].Contains(lat, lng) {
					return 276
				}
				if tzpolygon.Poly[2565].Contains(lat, lng) {
					return 287
				} else {
					return 241
				}
			} else {
				if tzpolygon.Poly[2566].Contains(lat, lng) {
					return 252
				} else {
					return 241
				}
			}
		} else if lat < 46.457794 {
			if lng < 96.034627 {
				if lat < 43.611892 {
					if tzpolygon.Poly[2567].Contains(lat, lng) {
						return 241
					}
					if tzpolygon.Poly[2568].Contains(lat, lng) {
						return 276
					} else {
						return 287
					}
				} else {
					if tzpolygon.Poly[2569].Contains(lat, lng) {
						return 276
					}
					if tzpolygon.Poly[2570].Contains(lat, lng) {
						return 287
					} else {
						return 241
					}
				}
			} else {
				if tzpolygon.Poly[2571].Contains(lat, lng) {
					return 276
				}
				if tzpolygon.Poly[2572].Contains(lat, lng) {
					return 286
				}
				if tzpolygon.Poly[2573].Contains(lat, lng) {
					return 287
				}
				if tzpolygon.Poly[2574].Contains(lat, lng) {
					return 287
				} else {
					return 241
				}
			}
		} else if lng < 96.034627 {
			if tzpolygon.Poly[2575].Contains(lat, lng) {
				return 252
			} else {
				return 241
			}
		} else if lat < 49.303697 {
			if tzpolygon.Poly[2576].Contains(lat, lng) {
				return 286
			}
			if tzpolygon.Poly[2577].Contains(lat, lng) {
				return 286
			} else {
				return 241
			}
		} else if lng < 97.487793 {
			if tzpolygon.Poly[2578].Contains(lat, lng) {
				return 252
			}
			if tzpolygon.Poly[2579].Contains(lat, lng) {
				return 286
			} else {
				return 241
			}
		} else {
			if tzpolygon.Poly[2580].Contains(lat, lng) {
				return 252
			} else {
				return 286
			}
		}
	} else if lat < 49.113709 {
		if lat < 39.248044 {
			return 276
		} else if lng < 107.076564 {
			if tzpolygon.Poly[2581].Contains(lat, lng) {
				return 241
			}
			if tzpolygon.Poly[2582].Contains(lat, lng) {
				return 276
			} else {
				return 286
			}
		} else if lat < 44.180876 {
			if tzpolygon.Poly[2583].Contains(lat, lng) {
				return 286
			} else {
				return 276
			}
		} else if lng < 111.144367 {
			return 286
		} else if lat < 46.647293 {
			if lng < 113.178269 {
				if tzpolygon.Poly[2584].Contains(lat, lng) {
					return 229
				}
				if tzpolygon.Poly[2585].Contains(lat, lng) {
					return 276
				} else {
					return 286
				}
			} else {
				if tzpolygon.Poly[2586].Contains(lat, lng) {
					return 276
				} else {
					return 229
				}
			}
		} else {
			if tzpolygon.Poly[2587].Contains(lat, lng) {
				return 286
			} else {
				return 229
			}
		}
	} else if lng < 107.076564 {
		if lng < 103.008762 {
			if lng < 100.974860 {
				if tzpolygon.Poly[2588].Contains(lat, lng) {
					return 242
				} else {
					return 286
				}
			} else if lat < 50.631654 {
				if tzpolygon.Poly[2589].Contains(lat, lng) {
					return 242
				} else {
					return 286
				}
			} else {
				if tzpolygon.Poly[2590].Contains(lat, lng) {
					return 286
				} else {
					return 242
				}
			}
		} else {
			if tzpolygon.Poly[2591].Contains(lat, lng) {
				return 242
			} else {
				return 286
			}
		}
	} else if lng < 111.144367 {
		if lng < 109.110466 {
			if lat < 50.631654 {
				if lng < 108.093515 {
					if tzpolygon.Poly[2592].Contains(lat, lng) {
						return 242
					}
					if tzpolygon.Poly[2593].Contains(lat, lng) {
						return 286
					} else {
						return 228
					}
				} else {
					if tzpolygon.Poly[2594].Contains(lat, lng) {
						return 242
					}
					if tzpolygon.Poly[2595].Contains(lat, lng) {
						return 286
					} else {
						return 228
					}
				}
			} else {
				if tzpolygon.Poly[2596].Contains(lat, lng) {
					return 228
				} else {
					return 242
				}
			}
		} else {
			if tzpolygon.Poly[2597].Contains(lat, lng) {
				return 242
			}
			if tzpolygon.Poly[2598].Contains(lat, lng) {
				return 286
			} else {
				return 228
			}
		}
	} else {
		if tzpolygon.Poly[2599].Contains(lat, lng) {
			return 229
		}
		if tzpolygon.Poly[2600].Contains(lat, lng) {
			return 242
		}
		if tzpolygon.Poly[2601].Contains(lat, lng) {
			return 286
		} else {
			return 228
		}
	}
}
