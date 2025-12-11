package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call46(lat, lng float64) int {
	if lat < 21.321781 {
		if lng < 147.443035 {
			if lng < 143.281718 {
				if lng < 136.322421 {
					if lng < 126.807256 {
						if lng < 116.028859 {
							if lat < 10.238836 {
								return 259
							} else {
								return 276
							}
						} else if lat < 7.511199 {
							if lng < 117.166690 {
								if tzpolygon.Poly[3001].Contains(lat, lng) {
									return 259
								} else {
									return 254
								}
							} else {
								if tzpolygon.Poly[3002].Contains(lat, lng) {
									return 254
								} else {
									return 259
								}
							}
						} else if lng < 116.978217 {
							if lat < 14.517725 {
								return 259
							} else {
								return 279
							}
						} else {
							if tzpolygon.Poly[3003].Contains(lat, lng) {
								return 276
							} else {
								return 259
							}
						}
					} else if lng < 134.771474 {
						return 416
					} else {
						return 284
					}
				} else {
					return 393
				}
			} else if lat < 13.857141 {
				if lat < 9.427387 {
					return 393
				} else {
					return 403
				}
			} else {
				return 421
			}
		} else if lng < 167.976848 {
			if lng < 152.946370 {
				return 393
			} else if lng < 162.595471 {
				if lng < 159.969720 {
					return 418
				} else {
					return 408
				}
			} else if lng < 166.231718 {
				return 408
			} else if lat < 9.602000 {
				if lng < 166.477771 {
					return 408
				} else if lat < 8.399960 {
					return 408
				} else {
					if tzpolygon.Poly[3004].Contains(lat, lng) {
						return 408
					} else {
						return 407
					}
				}
			} else if lat < 15.377747 {
				return 408
			} else {
				return 425
			}
		} else {
			return 408
		}
	} else if lat < 38.623477 {
		if lng < 132.146781 {
			if lng < 123.391367 {
				if lat < 25.829900 {
					if lng < 122.297000 {
						if lng < 118.546111 {
							if lat < 24.207778 {
								if tzpolygon.Poly[3005].Contains(lat, lng) {
									return 279
								} else {
									return 276
								}
							} else {
								if tzpolygon.Poly[3006].Contains(lat, lng) {
									return 276
								} else {
									return 279
								}
							}
						} else {
							if tzpolygon.Poly[3007].Contains(lat, lng) {
								return 276
							} else {
								return 279
							}
						}
					} else {
						return 284
					}
				} else if lng < 120.076944 {
					if lat < 26.037778 {
						if tzpolygon.Poly[3008].Contains(lat, lng) {
							return 276
						} else {
							return 279
						}
					} else {
						if tzpolygon.Poly[3009].Contains(lat, lng) {
							return 276
						} else {
							return 279
						}
					}
				} else if lng < 120.289722 {
					if tzpolygon.Poly[3010].Contains(lat, lng) {
						return 276
					} else {
						return 279
					}
				} else {
					if tzpolygon.Poly[3011].Contains(lat, lng) {
						return 279
					} else {
						return 276
					}
				}
			} else if lat < 32.448242 {
				return 284
			} else if lng < 129.832649 {
				if lat < 34.891740 {
					if tzpolygon.Poly[3012].Contains(lat, lng) {
						return 284
					}
					if tzpolygon.Poly[3013].Contains(lat, lng) {
						return 284
					} else {
						return 275
					}
				} else if lng < 128.374371 {
					if tzpolygon.Poly[3014].Contains(lat, lng) {
						return 268
					} else {
						return 275
					}
				} else {
					if tzpolygon.Poly[3015].Contains(lat, lng) {
						return 268
					} else {
						return 275
					}
				}
			} else if lat < 35.229229 {
				return 284
			} else {
				return 275
			}
		} else {
			return 284
		}
	} else if lng < 151.208001 {
		return call45(lat, lng)
	} else if lat < 55.565445 {
		if lng < 168.445805 {
			if lng < 156.831768 {
				if lng < 152.619038 {
					if tzpolygon.Poly[3016].Contains(lat, lng) {
						return 278
					} else {
						return 288
					}
				} else {
					if tzpolygon.Poly[3017].Contains(lat, lng) {
						return 247
					} else {
						return 278
					}
				}
			} else {
				return 247
			}
		} else {
			return 53
		}
	} else if lat < 71.770077 {
		if lng < 174.518872 {
			if lng < 162.863436 {
				if lat < 63.667761 {
					if lng < 157.035719 {
						if tzpolygon.Poly[3018].Contains(lat, lng) {
							return 247
						} else {
							return 257
						}
					} else if lat < 59.616603 {
						return 247
					} else if lng < 159.949578 {
						return 257
					} else if lat < 61.642182 {
						if tzpolygon.Poly[3019].Contains(lat, lng) {
							return 257
						} else {
							return 247
						}
					} else if lng < 161.406507 {
						return 257
					} else if lat < 62.654972 {
						if tzpolygon.Poly[3020].Contains(lat, lng) {
							return 257
						} else {
							return 247
						}
					} else {
						if tzpolygon.Poly[3021].Contains(lat, lng) {
							return 247
						} else {
							return 257
						}
					}
				} else if lng < 157.035719 {
					if lat < 67.718919 {
						if lng < 154.121860 {
							if tzpolygon.Poly[3022].Contains(lat, lng) {
								return 278
							} else {
								return 257
							}
						} else {
							if tzpolygon.Poly[3023].Contains(lat, lng) {
								return 257
							} else {
								return 278
							}
						}
					} else {
						return 278
					}
				} else if lat < 67.471376 {
					if lng < 159.949578 {
						if lat < 65.569569 {
							if tzpolygon.Poly[3024].Contains(lat, lng) {
								return 215
							} else {
								return 257
							}
						} else if lng < 158.492648 {
							if tzpolygon.Poly[3025].Contains(lat, lng) {
								return 215
							}
							if tzpolygon.Poly[3026].Contains(lat, lng) {
								return 215
							}
							if tzpolygon.Poly[3027].Contains(lat, lng) {
								return 257
							}
							if tzpolygon.Poly[3028].Contains(lat, lng) {
								return 257
							} else {
								return 278
							}
						} else {
							if tzpolygon.Poly[3029].Contains(lat, lng) {
								return 257
							}
							if tzpolygon.Poly[3030].Contains(lat, lng) {
								return 278
							}
							if tzpolygon.Poly[3031].Contains(lat, lng) {
								return 278
							}
							if tzpolygon.Poly[3032].Contains(lat, lng) {
								return 278
							} else {
								return 215
							}
						}
					} else {
						if tzpolygon.Poly[3033].Contains(lat, lng) {
							return 215
						}
						if tzpolygon.Poly[3034].Contains(lat, lng) {
							return 247
						}
						if tzpolygon.Poly[3035].Contains(lat, lng) {
							return 247
						} else {
							return 257
						}
					}
				} else if lng < 159.949578 {
					if tzpolygon.Poly[3036].Contains(lat, lng) {
						return 215
					} else {
						return 278
					}
				} else {
					if tzpolygon.Poly[3037].Contains(lat, lng) {
						return 215
					} else {
						return 278
					}
				}
			} else if lat < 63.303423 {
				if lng < 168.691154 {
					if tzpolygon.Poly[3038].Contains(lat, lng) {
						return 215
					} else {
						return 247
					}
				} else if lng < 171.605013 {
					if lat < 61.516254 {
						return 247
					} else if lng < 170.148084 {
						if tzpolygon.Poly[3039].Contains(lat, lng) {
							return 215
						}
						if tzpolygon.Poly[3040].Contains(lat, lng) {
							return 215
						} else {
							return 247
						}
					} else {
						if tzpolygon.Poly[3041].Contains(lat, lng) {
							return 247
						}
						if tzpolygon.Poly[3042].Contains(lat, lng) {
							return 247
						} else {
							return 215
						}
					}
				} else if lng < 173.061943 {
					if tzpolygon.Poly[3043].Contains(lat, lng) {
						return 215
					} else {
						return 247
					}
				} else {
					if tzpolygon.Poly[3044].Contains(lat, lng) {
						return 215
					} else {
						return 247
					}
				}
			} else if lng < 168.691154 {
				if lat < 67.050994 {
					if lng < 165.777295 {
						if lat < 65.177208 {
							if lng < 164.320366 {
								if tzpolygon.Poly[3045].Contains(lat, lng) {
									return 215
								}
								if tzpolygon.Poly[3046].Contains(lat, lng) {
									return 257
								}
								if tzpolygon.Poly[3047].Contains(lat, lng) {
									return 257
								}
								if tzpolygon.Poly[3048].Contains(lat, lng) {
									return 257
								} else {
									return 247
								}
							} else {
								if tzpolygon.Poly[3049].Contains(lat, lng) {
									return 247
								} else {
									return 215
								}
							}
						} else {
							return 215
						}
					} else {
						if tzpolygon.Poly[3050].Contains(lat, lng) {
							return 247
						} else {
							return 215
						}
					}
				} else {
					if tzpolygon.Poly[3051].Contains(lat, lng) {
						return 278
					} else {
						return 215
					}
				}
			} else {
				if tzpolygon.Poly[3052].Contains(lat, lng) {
					return 247
				} else {
					return 215
				}
			}
		} else {
			return 215
		}
	} else {
		return 290
	}
}
