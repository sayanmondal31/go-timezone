package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call40(lat, lng float64) int {
	if lat < 57.237834 {
		if lng < 71.677329 {
			if lat < 54.668015 {
				if lat < 54.184945 {
					if lng < 71.296101 {
						if tzpolygon.Poly[2602].Contains(lat, lng) {
							return 264
						} else {
							return 213
						}
					} else {
						if tzpolygon.Poly[2603].Contains(lat, lng) {
							return 213
						} else {
							return 264
						}
					}
				} else {
					if tzpolygon.Poly[2604].Contains(lat, lng) {
						return 213
					} else {
						return 264
					}
				}
			} else if lat < 56.765223 {
				if tzpolygon.Poly[2605].Contains(lat, lng) {
					return 293
				} else {
					return 264
				}
			} else {
				if tzpolygon.Poly[2606].Contains(lat, lng) {
					return 293
				} else {
					return 264
				}
			}
		} else if lng < 85.115957 {
			if lng < 78.396643 {
				if lng < 75.036986 {
					if lat < 54.693717 {
						if lng < 73.357157 {
							if lat < 53.421658 {
								return 213
							} else if lng < 72.517243 {
								if tzpolygon.Poly[2607].Contains(lat, lng) {
									return 264
								} else {
									return 213
								}
							} else {
								if tzpolygon.Poly[2608].Contains(lat, lng) {
									return 264
								}
								if tzpolygon.Poly[2609].Contains(lat, lng) {
									return 264
								} else {
									return 213
								}
							}
						} else {
							if tzpolygon.Poly[2610].Contains(lat, lng) {
								return 264
							} else {
								return 213
							}
						}
					} else {
						return 264
					}
				} else if lat < 54.693717 {
					if lng < 76.716814 {
						if tzpolygon.Poly[2611].Contains(lat, lng) {
							return 213
						}
						if tzpolygon.Poly[2612].Contains(lat, lng) {
							return 264
						} else {
							return 263
						}
					} else {
						if tzpolygon.Poly[2613].Contains(lat, lng) {
							return 213
						}
						if tzpolygon.Poly[2614].Contains(lat, lng) {
							return 213
						}
						if tzpolygon.Poly[2615].Contains(lat, lng) {
							return 224
						} else {
							return 263
						}
					}
				} else if lng < 76.716814 {
					if lat < 55.965775 {
						if tzpolygon.Poly[2616].Contains(lat, lng) {
							return 264
						}
						if tzpolygon.Poly[2617].Contains(lat, lng) {
							return 264
						} else {
							return 263
						}
					} else {
						if tzpolygon.Poly[2618].Contains(lat, lng) {
							return 264
						}
						if tzpolygon.Poly[2619].Contains(lat, lng) {
							return 285
						} else {
							return 263
						}
					}
				} else {
					if tzpolygon.Poly[2620].Contains(lat, lng) {
						return 285
					} else {
						return 263
					}
				}
			} else if lng < 81.756300 {
				if lat < 54.693717 {
					if lng < 80.076471 {
						if tzpolygon.Poly[2621].Contains(lat, lng) {
							return 213
						}
						if tzpolygon.Poly[2622].Contains(lat, lng) {
							return 263
						} else {
							return 224
						}
					} else {
						if tzpolygon.Poly[2623].Contains(lat, lng) {
							return 263
						}
						if tzpolygon.Poly[2624].Contains(lat, lng) {
							return 263
						}
						if tzpolygon.Poly[2625].Contains(lat, lng) {
							return 263
						} else {
							return 224
						}
					}
				} else {
					if tzpolygon.Poly[2626].Contains(lat, lng) {
						return 285
					} else {
						return 263
					}
				}
			} else if lat < 54.693717 {
				if lng < 83.436128 {
					if tzpolygon.Poly[2627].Contains(lat, lng) {
						return 263
					} else {
						return 224
					}
				} else {
					if tzpolygon.Poly[2628].Contains(lat, lng) {
						return 224
					}
					if tzpolygon.Poly[2629].Contains(lat, lng) {
						return 262
					} else {
						return 263
					}
				}
			} else if lng < 83.436128 {
				if tzpolygon.Poly[2630].Contains(lat, lng) {
					return 285
				} else {
					return 263
				}
			} else if lat < 55.965775 {
				if lng < 84.276043 {
					if tzpolygon.Poly[2631].Contains(lat, lng) {
						return 285
					} else {
						return 263
					}
				} else {
					if tzpolygon.Poly[2632].Contains(lat, lng) {
						return 263
					} else {
						return 262
					}
				}
			} else {
				if tzpolygon.Poly[2633].Contains(lat, lng) {
					return 262
				}
				if tzpolygon.Poly[2634].Contains(lat, lng) {
					return 263
				} else {
					return 285
				}
			}
		} else if lat < 55.866563 {
			if lng < 87.259300 {
				if tzpolygon.Poly[2635].Contains(lat, lng) {
					return 224
				} else {
					return 262
				}
			} else if lat < 54.008082 {
				if lng < 88.330972 {
					if tzpolygon.Poly[2636].Contains(lat, lng) {
						return 262
					} else {
						return 224
					}
				} else if lat < 53.078841 {
					if tzpolygon.Poly[2637].Contains(lat, lng) {
						return 224
					}
					if tzpolygon.Poly[2638].Contains(lat, lng) {
						return 252
					} else {
						return 262
					}
				} else {
					if tzpolygon.Poly[2639].Contains(lat, lng) {
						return 262
					} else {
						return 252
					}
				}
			} else {
				if tzpolygon.Poly[2640].Contains(lat, lng) {
					return 252
				} else {
					return 262
				}
			}
		} else if lng < 87.259300 {
			if tzpolygon.Poly[2641].Contains(lat, lng) {
				return 285
			} else {
				return 262
			}
		} else if lng < 88.330972 {
			if tzpolygon.Poly[2642].Contains(lat, lng) {
				return 285
			} else {
				return 262
			}
		} else {
			if tzpolygon.Poly[2643].Contains(lat, lng) {
				return 262
			}
			if tzpolygon.Poly[2644].Contains(lat, lng) {
				return 285
			} else {
				return 252
			}
		}
	} else if lat < 73.721756 {
		if lng < 80.335949 {
			if lat < 65.479795 {
				if lng < 75.802602 {
					if tzpolygon.Poly[2645].Contains(lat, lng) {
						return 285
					}
					if tzpolygon.Poly[2646].Contains(lat, lng) {
						return 293
					} else {
						return 264
					}
				} else if lat < 61.358814 {
					if lng < 78.069276 {
						if tzpolygon.Poly[2647].Contains(lat, lng) {
							return 264
						}
						if tzpolygon.Poly[2648].Contains(lat, lng) {
							return 293
						} else {
							return 285
						}
					} else {
						if tzpolygon.Poly[2649].Contains(lat, lng) {
							return 293
						} else {
							return 285
						}
					}
				} else {
					return 293
				}
			} else if lng < 75.802602 {
				return 293
			} else if lat < 69.600775 {
				if tzpolygon.Poly[2650].Contains(lat, lng) {
					return 252
				} else {
					return 293
				}
			} else if lng < 78.069276 {
				if tzpolygon.Poly[2651].Contains(lat, lng) {
					return 252
				} else {
					return 293
				}
			} else if lat < 71.661266 {
				if lng < 79.202613 {
					if tzpolygon.Poly[2652].Contains(lat, lng) {
						return 252
					}
					if tzpolygon.Poly[2653].Contains(lat, lng) {
						return 252
					}
					if tzpolygon.Poly[2654].Contains(lat, lng) {
						return 252
					} else {
						return 293
					}
				} else {
					if tzpolygon.Poly[2655].Contains(lat, lng) {
						return 293
					}
					if tzpolygon.Poly[2656].Contains(lat, lng) {
						return 293
					}
					if tzpolygon.Poly[2657].Contains(lat, lng) {
						return 293
					} else {
						return 252
					}
				}
			} else {
				if tzpolygon.Poly[2658].Contains(lat, lng) {
					return 293
				} else {
					return 252
				}
			}
		} else if lat < 65.479795 {
			if lng < 84.869297 {
				if lat < 61.358814 {
					if tzpolygon.Poly[2659].Contains(lat, lng) {
						return 252
					}
					if tzpolygon.Poly[2660].Contains(lat, lng) {
						return 293
					} else {
						return 285
					}
				} else {
					if tzpolygon.Poly[2661].Contains(lat, lng) {
						return 252
					}
					if tzpolygon.Poly[2662].Contains(lat, lng) {
						return 252
					} else {
						return 293
					}
				}
			} else if lat < 61.358814 {
				if tzpolygon.Poly[2663].Contains(lat, lng) {
					return 285
				}
				if tzpolygon.Poly[2664].Contains(lat, lng) {
					return 293
				} else {
					return 252
				}
			} else if lng < 87.135970 {
				if lat < 63.419305 {
					if tzpolygon.Poly[2665].Contains(lat, lng) {
						return 293
					}
					if tzpolygon.Poly[2666].Contains(lat, lng) {
						return 293
					} else {
						return 252
					}
				} else {
					if tzpolygon.Poly[2667].Contains(lat, lng) {
						return 293
					} else {
						return 252
					}
				}
			} else {
				return 252
			}
		} else if lng < 84.869297 {
			if lat < 69.600775 {
				if lng < 82.602623 {
					if lat < 67.540285 {
						if tzpolygon.Poly[2668].Contains(lat, lng) {
							return 252
						}
						if tzpolygon.Poly[2669].Contains(lat, lng) {
							return 252
						}
						if tzpolygon.Poly[2670].Contains(lat, lng) {
							return 252
						} else {
							return 293
						}
					} else if lng < 81.469286 {
						if tzpolygon.Poly[2671].Contains(lat, lng) {
							return 293
						} else {
							return 252
						}
					} else {
						if tzpolygon.Poly[2672].Contains(lat, lng) {
							return 293
						}
						if tzpolygon.Poly[2673].Contains(lat, lng) {
							return 293
						}
						if tzpolygon.Poly[2674].Contains(lat, lng) {
							return 293
						} else {
							return 252
						}
					}
				} else {
					if tzpolygon.Poly[2675].Contains(lat, lng) {
						return 293
					}
					if tzpolygon.Poly[2676].Contains(lat, lng) {
						return 293
					} else {
						return 252
					}
				}
			} else {
				if tzpolygon.Poly[2677].Contains(lat, lng) {
					return 293
				}
				if tzpolygon.Poly[2678].Contains(lat, lng) {
					return 293
				} else {
					return 252
				}
			}
		} else {
			return 252
		}
	} else {
		return 252
	}
}
