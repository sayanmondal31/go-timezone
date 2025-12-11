package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call43(lat, lng float64) int {
	if lng < 79.395921 {
		if lng < 60.054577 {
			if lat < 19.000000 {
				if lng < 51.617770 {
					if lat < 14.411063 {
						if lng < 40.259453 {
							if tzpolygon.Poly[2793].Contains(lat, lng) {
								return 5
							} else {
								return 3
							}
						} else if lng < 45.938612 {
							if lat < 10.435032 {
								if tzpolygon.Poly[2794].Contains(lat, lng) {
									return 41
								} else {
									return 3
								}
							} else if lng < 43.099032 {
								if lat < 12.423047 {
									if tzpolygon.Poly[2795].Contains(lat, lng) {
										return 3
									}
									if tzpolygon.Poly[2796].Contains(lat, lng) {
										return 5
									}
									if tzpolygon.Poly[2797].Contains(lat, lng) {
										return 41
									} else {
										return 19
									}
								} else {
									if tzpolygon.Poly[2798].Contains(lat, lng) {
										return 3
									}
									if tzpolygon.Poly[2799].Contains(lat, lng) {
										return 19
									}
									if tzpolygon.Poly[2800].Contains(lat, lng) {
										return 19
									}
									if tzpolygon.Poly[2801].Contains(lat, lng) {
										return 212
									} else {
										return 5
									}
								}
							} else {
								if tzpolygon.Poly[2802].Contains(lat, lng) {
									return 5
								}
								if tzpolygon.Poly[2803].Contains(lat, lng) {
									return 19
								}
								if tzpolygon.Poly[2804].Contains(lat, lng) {
									return 41
								} else {
									return 212
								}
							}
						} else {
							if tzpolygon.Poly[2805].Contains(lat, lng) {
								return 3
							}
							if tzpolygon.Poly[2806].Contains(lat, lng) {
								return 212
							} else {
								return 41
							}
						}
					} else if lng < 45.922675 {
						if lng < 43.075128 {
							if tzpolygon.Poly[2807].Contains(lat, lng) {
								return 5
							}
							if tzpolygon.Poly[2808].Contains(lat, lng) {
								return 272
							} else {
								return 212
							}
						} else if lat < 16.705531 {
							if tzpolygon.Poly[2809].Contains(lat, lng) {
								return 272
							} else {
								return 212
							}
						} else {
							if tzpolygon.Poly[2810].Contains(lat, lng) {
								return 212
							} else {
								return 272
							}
						}
					} else {
						if tzpolygon.Poly[2811].Contains(lat, lng) {
							return 272
						} else {
							return 212
						}
					}
				} else if lat < 12.912992 {
					return 212
				} else if lng < 52.000000 {
					if tzpolygon.Poly[2812].Contains(lat, lng) {
						return 272
					} else {
						return 212
					}
				} else {
					if tzpolygon.Poly[2813].Contains(lat, lng) {
						return 212
					} else {
						return 260
					}
				}
			} else if lng < 51.873474 {
				if lat < 26.687244 {
					if lng < 46.050527 {
						return 272
					} else if lat < 22.843622 {
						return 272
					} else if lng < 48.962001 {
						return 272
					} else if lat < 24.765433 {
						if tzpolygon.Poly[2814].Contains(lat, lng) {
							return 234
						}
						if tzpolygon.Poly[2815].Contains(lat, lng) {
							return 269
						} else {
							return 272
						}
					} else {
						if tzpolygon.Poly[2816].Contains(lat, lng) {
							return 221
						}
						if tzpolygon.Poly[2817].Contains(lat, lng) {
							return 272
						} else {
							return 269
						}
					}
				} else if lng < 50.475558 {
					if tzpolygon.Poly[2818].Contains(lat, lng) {
						return 282
					} else {
						return 272
					}
				} else {
					return 282
				}
			} else if lat < 25.008764 {
				if lng < 55.964026 {
					if lat < 22.004382 {
						if tzpolygon.Poly[2819].Contains(lat, lng) {
							return 272
						} else {
							return 260
						}
					} else {
						if tzpolygon.Poly[2820].Contains(lat, lng) {
							return 260
						}
						if tzpolygon.Poly[2821].Contains(lat, lng) {
							return 260
						}
						if tzpolygon.Poly[2822].Contains(lat, lng) {
							return 269
						}
						if tzpolygon.Poly[2823].Contains(lat, lng) {
							return 269
						}
						if tzpolygon.Poly[2824].Contains(lat, lng) {
							return 272
						} else {
							return 234
						}
					}
				} else {
					if tzpolygon.Poly[2825].Contains(lat, lng) {
						return 234
					}
					if tzpolygon.Poly[2826].Contains(lat, lng) {
						return 234
					} else {
						return 260
					}
				}
			} else if lng < 53.252289 {
				if lat < 25.361546 {
					if lng < 52.455827 {
						if tzpolygon.Poly[2827].Contains(lat, lng) {
							return 234
						} else {
							return 269
						}
					} else {
						return 234
					}
				} else if lat < 26.221460 {
					return 269
				} else {
					return 282
				}
			} else if lng < 54.461109 {
				if lat < 25.580043 {
					return 234
				} else {
					return 282
				}
			} else if lng < 57.257843 {
				if lat < 26.627876 {
					if lng < 55.859476 {
						if tzpolygon.Poly[2828].Contains(lat, lng) {
							return 282
						} else {
							return 234
						}
					} else {
						if tzpolygon.Poly[2829].Contains(lat, lng) {
							return 234
						}
						if tzpolygon.Poly[2830].Contains(lat, lng) {
							return 234
						}
						if tzpolygon.Poly[2831].Contains(lat, lng) {
							return 282
						}
						if tzpolygon.Poly[2832].Contains(lat, lng) {
							return 282
						} else {
							return 260
						}
					}
				} else {
					if tzpolygon.Poly[2833].Contains(lat, lng) {
						return 260
					} else {
						return 282
					}
				}
			} else {
				return 282
			}
		} else if lat < 12.113083 {
			if lat < 7.310625 {
				return 385
			} else {
				return 251
			}
		} else if lat < 12.577255 {
			return 251
		} else if lng < 63.333270 {
			if lat < 26.544310 {
				if tzpolygon.Poly[2834].Contains(lat, lng) {
					return 282
				} else {
					return 248
				}
			} else {
				if tzpolygon.Poly[2835].Contains(lat, lng) {
					return 282
				} else {
					return 248
				}
			}
		} else if lng < 71.364596 {
			if lng < 67.348933 {
				return 248
			} else if lat < 24.345118 {
				if tzpolygon.Poly[2836].Contains(lat, lng) {
					return 248
				}
				if tzpolygon.Poly[2837].Contains(lat, lng) {
					return 248
				} else {
					return 251
				}
			} else if lng < 69.356764 {
				return 248
			} else if lat < 26.296053 {
				if tzpolygon.Poly[2838].Contains(lat, lng) {
					return 251
				}
				if tzpolygon.Poly[2839].Contains(lat, lng) {
					return 251
				} else {
					return 248
				}
			} else {
				if tzpolygon.Poly[2840].Contains(lat, lng) {
					return 251
				} else {
					return 248
				}
			}
		} else {
			if tzpolygon.Poly[2841].Contains(lat, lng) {
				return 248
			} else {
				return 251
			}
		}
	} else if lng < 109.670985 {
		if lng < 94.478373 {
			if lat < 14.389697 {
				if lng < 82.081014 {
					if lat < 9.534601 {
						if tzpolygon.Poly[2842].Contains(lat, lng) {
							return 251
						} else {
							return 230
						}
					} else {
						if tzpolygon.Poly[2843].Contains(lat, lng) {
							return 230
						} else {
							return 251
						}
					}
				} else if lat < 13.661110 {
					return 251
				} else {
					if tzpolygon.Poly[2844].Contains(lat, lng) {
						return 251
					} else {
						return 292
					}
				}
			} else {
				return call29(lat, lng)
			}
		} else {
			return call31(lat, lng)
		}
	} else if lat < 10.229958 {
		if lng < 112.663898 {
			return 239
		} else {
			return 276
		}
	} else if lat < 11.398160 {
		if lat < 11.249496 {
			if tzpolygon.Poly[2845].Contains(lat, lng) {
				return 276
			} else {
				return 259
			}
		} else {
			return 239
		}
	} else if lng < 112.952690 {
		return 276
	} else if lng < 113.630139 {
		if tzpolygon.Poly[2846].Contains(lat, lng) {
			return 276
		} else {
			return 256
		}
	} else {
		if tzpolygon.Poly[2847].Contains(lat, lng) {
			return 276
		} else {
			return 240
		}
	}
}
