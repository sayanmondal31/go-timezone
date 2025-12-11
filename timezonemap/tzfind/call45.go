package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call45(lat, lng float64) int {
	if lng < 137.019431 {
		if lat < 72.169153 {
			if lng < 122.145820 {
				if lat < 55.396315 {
					if lat < 47.009896 {
						if lat < 42.816687 {
							return 276
						} else if lng < 118.678995 {
							if tzpolygon.Poly[2921].Contains(lat, lng) {
								return 276
							} else {
								return 229
							}
						} else {
							if tzpolygon.Poly[2922].Contains(lat, lng) {
								return 229
							} else {
								return 276
							}
						}
					} else if lat < 51.203105 {
						if lng < 118.678995 {
							if lat < 49.106501 {
								if tzpolygon.Poly[2923].Contains(lat, lng) {
									return 276
								} else {
									return 229
								}
							} else {
								if tzpolygon.Poly[2924].Contains(lat, lng) {
									return 229
								}
								if tzpolygon.Poly[2925].Contains(lat, lng) {
									return 276
								} else {
									return 228
								}
							}
						} else if lat < 49.106501 {
							if tzpolygon.Poly[2926].Contains(lat, lng) {
								return 229
							} else {
								return 276
							}
						} else {
							if tzpolygon.Poly[2927].Contains(lat, lng) {
								return 228
							} else {
								return 276
							}
						}
					} else if lng < 118.678995 {
						if lat < 53.299710 {
							return 228
						} else if lng < 116.945583 {
							if lat < 54.348013 {
								if tzpolygon.Poly[2928].Contains(lat, lng) {
									return 242
								} else {
									return 228
								}
							} else {
								if tzpolygon.Poly[2929].Contains(lat, lng) {
									return 242
								} else {
									return 228
								}
							}
						} else {
							return 228
						}
					} else if lat < 53.299710 {
						if lng < 120.412408 {
							if tzpolygon.Poly[2930].Contains(lat, lng) {
								return 276
							}
							if tzpolygon.Poly[2931].Contains(lat, lng) {
								return 276
							} else {
								return 228
							}
						} else {
							if tzpolygon.Poly[2932].Contains(lat, lng) {
								return 228
							}
							if tzpolygon.Poly[2933].Contains(lat, lng) {
								return 228
							}
							if tzpolygon.Poly[2934].Contains(lat, lng) {
								return 228
							} else {
								return 276
							}
						}
					} else if lng < 120.412408 {
						return 228
					} else if lat < 54.348013 {
						if tzpolygon.Poly[2935].Contains(lat, lng) {
							return 276
						}
						if tzpolygon.Poly[2936].Contains(lat, lng) {
							return 276
						}
						if tzpolygon.Poly[2937].Contains(lat, lng) {
							return 291
						} else {
							return 228
						}
					} else {
						if tzpolygon.Poly[2938].Contains(lat, lng) {
							return 291
						} else {
							return 228
						}
					}
				} else if lat < 63.782734 {
					if lat < 59.589524 {
						if lng < 118.678995 {
							if lat < 57.492920 {
								if lng < 116.945583 {
									if tzpolygon.Poly[2939].Contains(lat, lng) {
										return 242
									} else {
										return 228
									}
								} else {
									if tzpolygon.Poly[2940].Contains(lat, lng) {
										return 242
									} else {
										return 228
									}
								}
							} else if lng < 116.945583 {
								return 242
							} else if lat < 58.541222 {
								if tzpolygon.Poly[2941].Contains(lat, lng) {
									return 242
								} else {
									return 228
								}
							} else {
								if tzpolygon.Poly[2942].Contains(lat, lng) {
									return 291
								}
								if tzpolygon.Poly[2943].Contains(lat, lng) {
									return 291
								}
								if tzpolygon.Poly[2944].Contains(lat, lng) {
									return 291
								} else {
									return 242
								}
							}
						} else if lat < 57.492920 {
							if lng < 120.412408 {
								if lat < 56.444617 {
									if tzpolygon.Poly[2945].Contains(lat, lng) {
										return 291
									}
									if tzpolygon.Poly[2946].Contains(lat, lng) {
										return 291
									} else {
										return 228
									}
								} else {
									if tzpolygon.Poly[2947].Contains(lat, lng) {
										return 228
									} else {
										return 291
									}
								}
							} else {
								if tzpolygon.Poly[2948].Contains(lat, lng) {
									return 228
								}
								if tzpolygon.Poly[2949].Contains(lat, lng) {
									return 228
								} else {
									return 291
								}
							}
						} else if lng < 120.412408 {
							if lat < 58.541222 {
								if tzpolygon.Poly[2950].Contains(lat, lng) {
									return 228
								}
								if tzpolygon.Poly[2951].Contains(lat, lng) {
									return 242
								} else {
									return 291
								}
							} else {
								if tzpolygon.Poly[2952].Contains(lat, lng) {
									return 242
								}
								if tzpolygon.Poly[2953].Contains(lat, lng) {
									return 242
								} else {
									return 291
								}
							}
						} else {
							return 291
						}
					} else {
						if tzpolygon.Poly[2954].Contains(lat, lng) {
							return 242
						}
						if tzpolygon.Poly[2955].Contains(lat, lng) {
							return 242
						} else {
							return 291
						}
					}
				} else {
					return 291
				}
			} else {
				return call44(lat, lng)
			}
		} else if lng < 130.330840 {
			return 291
		} else {
			return 290
		}
	} else if lat < 55.394243 {
		if lat < 41.606056 {
			return 284
		} else if lng < 145.050145 {
			if lat < 48.500150 {
				if lng < 141.034788 {
					if tzpolygon.Poly[2956].Contains(lat, lng) {
						return 274
					}
					if tzpolygon.Poly[2957].Contains(lat, lng) {
						return 284
					}
					if tzpolygon.Poly[2958].Contains(lat, lng) {
						return 284
					} else {
						return 290
					}
				} else {
					if tzpolygon.Poly[2959].Contains(lat, lng) {
						return 284
					} else {
						return 274
					}
				}
			} else if lng < 141.034788 {
				return 290
			} else {
				if tzpolygon.Poly[2960].Contains(lat, lng) {
					return 290
				} else {
					return 274
				}
			}
		} else {
			if tzpolygon.Poly[2961].Contains(lat, lng) {
				return 284
			} else {
				return 288
			}
		}
	} else if lat < 56.593646 {
		return 290
	} else if lat < 72.761219 {
		if lat < 65.575894 {
			if lng < 141.011174 {
				if lat < 61.084770 {
					if tzpolygon.Poly[2962].Contains(lat, lng) {
						return 250
					} else {
						return 290
					}
				} else if lat < 63.330332 {
					if lng < 139.015303 {
						if tzpolygon.Poly[2963].Contains(lat, lng) {
							return 290
						} else {
							return 250
						}
					} else if lat < 62.207551 {
						if tzpolygon.Poly[2964].Contains(lat, lng) {
							return 250
						} else {
							return 290
						}
					} else {
						if tzpolygon.Poly[2965].Contains(lat, lng) {
							return 288
						}
						if tzpolygon.Poly[2966].Contains(lat, lng) {
							return 290
						} else {
							return 250
						}
					}
				} else if lng < 139.015303 {
					return 250
				} else if lat < 64.453113 {
					if tzpolygon.Poly[2967].Contains(lat, lng) {
						return 288
					} else {
						return 250
					}
				} else {
					if tzpolygon.Poly[2968].Contains(lat, lng) {
						return 250
					}
					if tzpolygon.Poly[2969].Contains(lat, lng) {
						return 278
					} else {
						return 288
					}
				}
			} else if lng < 146.109588 {
				if lat < 61.832713 {
					if tzpolygon.Poly[2970].Contains(lat, lng) {
						return 257
					}
					if tzpolygon.Poly[2971].Contains(lat, lng) {
						return 288
					}
					if tzpolygon.Poly[2972].Contains(lat, lng) {
						return 288
					} else {
						return 290
					}
				} else if lng < 143.560381 {
					if lat < 63.704303 {
						if tzpolygon.Poly[2973].Contains(lat, lng) {
							return 290
						} else {
							return 288
						}
					} else {
						if tzpolygon.Poly[2974].Contains(lat, lng) {
							return 278
						} else {
							return 288
						}
					}
				} else if lat < 63.704303 {
					if lng < 144.834984 {
						if tzpolygon.Poly[2975].Contains(lat, lng) {
							return 257
						}
						if tzpolygon.Poly[2976].Contains(lat, lng) {
							return 290
						}
						if tzpolygon.Poly[2977].Contains(lat, lng) {
							return 290
						} else {
							return 288
						}
					} else if lat < 62.768508 {
						if lng < 145.472286 {
							if tzpolygon.Poly[2978].Contains(lat, lng) {
								return 288
							}
							if tzpolygon.Poly[2979].Contains(lat, lng) {
								return 290
							} else {
								return 257
							}
						} else {
							if tzpolygon.Poly[2980].Contains(lat, lng) {
								return 288
							}
							if tzpolygon.Poly[2981].Contains(lat, lng) {
								return 290
							} else {
								return 257
							}
						}
					} else {
						if tzpolygon.Poly[2982].Contains(lat, lng) {
							return 257
						} else {
							return 288
						}
					}
				} else {
					if tzpolygon.Poly[2983].Contains(lat, lng) {
						return 257
					}
					if tzpolygon.Poly[2984].Contains(lat, lng) {
						return 278
					} else {
						return 288
					}
				}
			} else if lat < 62.117818 {
				if lng < 148.658794 {
					if lat < 60.532987 {
						if tzpolygon.Poly[2985].Contains(lat, lng) {
							return 290
						} else {
							return 257
						}
					} else {
						if tzpolygon.Poly[2986].Contains(lat, lng) {
							return 290
						} else {
							return 257
						}
					}
				} else {
					return 257
				}
			} else if lng < 148.658794 {
				if tzpolygon.Poly[2987].Contains(lat, lng) {
					return 278
				}
				if tzpolygon.Poly[2988].Contains(lat, lng) {
					return 288
				} else {
					return 257
				}
			} else {
				if tzpolygon.Poly[2989].Contains(lat, lng) {
					return 278
				} else {
					return 257
				}
			}
		} else if lng < 144.113716 {
			if lat < 69.168556 {
				if lng < 140.566574 {
					if lat < 67.372225 {
						if lng < 138.793002 {
							if tzpolygon.Poly[2990].Contains(lat, lng) {
								return 250
							}
							if tzpolygon.Poly[2991].Contains(lat, lng) {
								return 278
							} else {
								return 290
							}
						} else if lat < 66.474060 {
							if tzpolygon.Poly[2992].Contains(lat, lng) {
								return 250
							}
							if tzpolygon.Poly[2993].Contains(lat, lng) {
								return 278
							} else {
								return 290
							}
						} else {
							if tzpolygon.Poly[2994].Contains(lat, lng) {
								return 290
							}
							if tzpolygon.Poly[2995].Contains(lat, lng) {
								return 290
							} else {
								return 278
							}
						}
					} else {
						if tzpolygon.Poly[2996].Contains(lat, lng) {
							return 278
						} else {
							return 290
						}
					}
				} else {
					if tzpolygon.Poly[2997].Contains(lat, lng) {
						return 290
					} else {
						return 278
					}
				}
			} else if lng < 140.566574 {
				return 290
			} else if lat < 70.964888 {
				if tzpolygon.Poly[2998].Contains(lat, lng) {
					return 290
				} else {
					return 278
				}
			} else {
				if tzpolygon.Poly[2999].Contains(lat, lng) {
					return 278
				} else {
					return 290
				}
			}
		} else {
			if tzpolygon.Poly[3000].Contains(lat, lng) {
				return 290
			} else {
				return 278
			}
		}
	} else {
		return 290
	}
}
