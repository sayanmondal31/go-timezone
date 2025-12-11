package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call42(lat, lng float64) int {
	if lat < 52.149600 {
		if lng < 87.315632 {
			if lat < 39.621629 {
				if lng < 70.534430 {
					if lat < 34.047710 {
						if lat < 33.798521 {
							if tzpolygon.Poly[2730].Contains(lat, lng) {
								return 246
							} else {
								return 248
							}
						} else {
							if tzpolygon.Poly[2731].Contains(lat, lng) {
								return 248
							} else {
								return 246
							}
						}
					} else if lat < 38.208711 {
						if tzpolygon.Poly[2732].Contains(lat, lng) {
							return 235
						} else {
							return 246
						}
					} else {
						if tzpolygon.Poly[2733].Contains(lat, lng) {
							return 226
						} else {
							return 235
						}
					}
				} else if lng < 78.925031 {
					return call37(lat, lng)
				} else if lat < 33.934308 {
					if lng < 83.120331 {
						if lat < 31.090648 {
							if lng < 81.022681 {
								if lat < 29.668817 {
									if tzpolygon.Poly[2734].Contains(lat, lng) {
										return 251
									} else {
										return 249
									}
								} else {
									if tzpolygon.Poly[2735].Contains(lat, lng) {
										return 249
									}
									if tzpolygon.Poly[2736].Contains(lat, lng) {
										return 276
									} else {
										return 251
									}
								}
							} else if lat < 29.668817 {
								if tzpolygon.Poly[2737].Contains(lat, lng) {
									return 251
								}
								if tzpolygon.Poly[2738].Contains(lat, lng) {
									return 276
								}
								if tzpolygon.Poly[2739].Contains(lat, lng) {
									return 276
								} else {
									return 249
								}
							} else if lng < 82.071506 {
								if tzpolygon.Poly[2740].Contains(lat, lng) {
									return 251
								}
								if tzpolygon.Poly[2741].Contains(lat, lng) {
									return 276
								} else {
									return 249
								}
							} else {
								if tzpolygon.Poly[2742].Contains(lat, lng) {
									return 249
								}
								if tzpolygon.Poly[2743].Contains(lat, lng) {
									return 249
								} else {
									return 276
								}
							}
						} else {
							if tzpolygon.Poly[2744].Contains(lat, lng) {
								return 251
							}
							if tzpolygon.Poly[2745].Contains(lat, lng) {
								return 251
							} else {
								return 276
							}
						}
					} else if lat < 31.090648 {
						if lng < 85.217982 {
							if lat < 29.668817 {
								if lng < 84.169157 {
									if tzpolygon.Poly[2746].Contains(lat, lng) {
										return 276
									}
									if tzpolygon.Poly[2747].Contains(lat, lng) {
										return 276
									} else {
										return 249
									}
								} else {
									if tzpolygon.Poly[2748].Contains(lat, lng) {
										return 276
									} else {
										return 249
									}
								}
							} else {
								return 276
							}
						} else {
							if tzpolygon.Poly[2749].Contains(lat, lng) {
								return 249
							} else {
								return 276
							}
						}
					} else {
						return 276
					}
				} else {
					if tzpolygon.Poly[2750].Contains(lat, lng) {
						return 251
					}
					if tzpolygon.Poly[2751].Contains(lat, lng) {
						return 276
					} else {
						return 287
					}
				}
			} else if lng < 73.139736 {
				if lat < 40.785252 {
					if lng < 70.983890 {
						if lat < 39.891552 {
							if tzpolygon.Poly[2752].Contains(lat, lng) {
								return 226
							} else {
								return 235
							}
						} else if lng < 70.470557 {
							if tzpolygon.Poly[2753].Contains(lat, lng) {
								return 226
							}
							if tzpolygon.Poly[2754].Contains(lat, lng) {
								return 280
							}
							if tzpolygon.Poly[2755].Contains(lat, lng) {
								return 280
							} else {
								return 235
							}
						} else {
							if tzpolygon.Poly[2756].Contains(lat, lng) {
								return 226
							}
							if tzpolygon.Poly[2757].Contains(lat, lng) {
								return 226
							}
							if tzpolygon.Poly[2758].Contains(lat, lng) {
								return 280
							} else {
								return 235
							}
						}
					} else if lng < 71.226069 {
						if lat < 40.185134 {
							if tzpolygon.Poly[2759].Contains(lat, lng) {
								return 226
							} else {
								return 280
							}
						} else if lat < 40.267114 {
							if tzpolygon.Poly[2760].Contains(lat, lng) {
								return 280
							} else {
								return 226
							}
						} else {
							if tzpolygon.Poly[2761].Contains(lat, lng) {
								return 280
							} else {
								return 226
							}
						}
					} else if lat < 40.008003 {
						if tzpolygon.Poly[2762].Contains(lat, lng) {
							return 226
						} else {
							return 280
						}
					} else if lng < 72.182902 {
						if tzpolygon.Poly[2763].Contains(lat, lng) {
							return 226
						} else {
							return 280
						}
					} else {
						if tzpolygon.Poly[2764].Contains(lat, lng) {
							return 280
						} else {
							return 226
						}
					}
				} else if lat < 46.467426 {
					if lat < 43.626339 {
						if lng < 71.548480 {
							if lat < 42.205796 {
								if lng < 70.752853 {
									if lat < 41.495524 {
										if tzpolygon.Poly[2765].Contains(lat, lng) {
											return 226
										}
										if tzpolygon.Poly[2766].Contains(lat, lng) {
											return 226
										}
										if tzpolygon.Poly[2767].Contains(lat, lng) {
											return 235
										}
										if tzpolygon.Poly[2768].Contains(lat, lng) {
											return 235
										} else {
											return 280
										}
									} else {
										if tzpolygon.Poly[2769].Contains(lat, lng) {
											return 213
										}
										if tzpolygon.Poly[2770].Contains(lat, lng) {
											return 226
										} else {
											return 280
										}
									}
								} else {
									if tzpolygon.Poly[2771].Contains(lat, lng) {
										return 213
									}
									if tzpolygon.Poly[2772].Contains(lat, lng) {
										return 213
									}
									if tzpolygon.Poly[2773].Contains(lat, lng) {
										return 226
									} else {
										return 280
									}
								}
							} else {
								if tzpolygon.Poly[2774].Contains(lat, lng) {
									return 226
								}
								if tzpolygon.Poly[2775].Contains(lat, lng) {
									return 280
								}
								if tzpolygon.Poly[2776].Contains(lat, lng) {
									return 280
								} else {
									return 213
								}
							}
						} else if lat < 42.205796 {
							if tzpolygon.Poly[2777].Contains(lat, lng) {
								return 280
							} else {
								return 226
							}
						} else {
							if tzpolygon.Poly[2778].Contains(lat, lng) {
								return 226
							} else {
								return 213
							}
						}
					} else {
						return 213
					}
				} else {
					return 213
				}
			} else {
				return call38(lat, lng)
			}
		} else if lat < 29.382378 {
			if lng < 97.274264 {
				if lng < 92.294948 {
					return 276
				} else if lng < 94.784606 {
					if tzpolygon.Poly[2779].Contains(lat, lng) {
						return 251
					} else {
						return 276
					}
				} else if lng < 96.029435 {
					if tzpolygon.Poly[2780].Contains(lat, lng) {
						return 276
					} else {
						return 251
					}
				} else {
					if tzpolygon.Poly[2781].Contains(lat, lng) {
						return 251
					} else {
						return 276
					}
				}
			} else {
				if tzpolygon.Poly[2782].Contains(lat, lng) {
					return 292
				} else {
					return 276
				}
			}
		} else {
			return call39(lat, lng)
		}
	} else if lat < 74.893845 {
		if lng < 71.269255 {
			if lat < 56.046981 {
				if lat < 54.609784 {
					if tzpolygon.Poly[2783].Contains(lat, lng) {
						return 264
					} else {
						return 213
					}
				} else {
					if tzpolygon.Poly[2784].Contains(lat, lng) {
						return 213
					}
					if tzpolygon.Poly[2785].Contains(lat, lng) {
						return 293
					} else {
						return 264
					}
				}
			} else if lat < 56.691085 {
				if lat < 56.361732 {
					if lng < 70.948417 {
						if lat < 56.304836 {
							if tzpolygon.Poly[2786].Contains(lat, lng) {
								return 264
							} else {
								return 293
							}
						} else {
							if tzpolygon.Poly[2787].Contains(lat, lng) {
								return 264
							} else {
								return 293
							}
						}
					} else if lng < 71.092014 {
						if tzpolygon.Poly[2788].Contains(lat, lng) {
							return 293
						} else {
							return 264
						}
					} else {
						if tzpolygon.Poly[2789].Contains(lat, lng) {
							return 293
						} else {
							return 264
						}
					}
				} else {
					if tzpolygon.Poly[2790].Contains(lat, lng) {
						return 293
					}
					if tzpolygon.Poly[2791].Contains(lat, lng) {
						return 293
					} else {
						return 264
					}
				}
			} else {
				if tzpolygon.Poly[2792].Contains(lat, lng) {
					return 264
				} else {
					return 293
				}
			}
		} else if lng < 89.402644 {
			return call40(lat, lng)
		} else {
			return call41(lat, lng)
		}
	} else {
		return 252
	}
}
