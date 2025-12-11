package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call3(lat, lng float64) int {
	if lng < -88.500000 {
		if lat < 53.375000 {
			if lng < -107.756288 {
				if tzpolygon.Poly[213].Contains(lat, lng) {
					return 173
				} else {
					return 188
				}
			} else if lng < -101.392420 {
				if tzpolygon.Poly[214].Contains(lat, lng) {
					return 197
				} else {
					return 173
				}
			} else {
				if tzpolygon.Poly[215].Contains(lat, lng) {
					return 193
				} else {
					return 197
				}
			}
		} else if lat < 59.999511 {
			if lng < -101.735099 {
				if lat < 53.710706 {
					if tzpolygon.Poly[216].Contains(lat, lng) {
						return 197
					} else {
						return 173
					}
				} else {
					if tzpolygon.Poly[217].Contains(lat, lng) {
						return 197
					}
					if tzpolygon.Poly[218].Contains(lat, lng) {
						return 199
					} else {
						return 173
					}
				}
			} else if lng < -95.117549 {
				return 197
			} else if lat < 56.687256 {
				if tzpolygon.Poly[219].Contains(lat, lng) {
					return 171
				}
				if tzpolygon.Poly[220].Contains(lat, lng) {
					return 193
				} else {
					return 197
				}
			} else if lng < -91.808775 {
				if lat < 58.343286 {
					if tzpolygon.Poly[221].Contains(lat, lng) {
						return 171
					} else {
						return 197
					}
				} else {
					if tzpolygon.Poly[222].Contains(lat, lng) {
						return 197
					} else {
						return 171
					}
				}
			} else {
				if tzpolygon.Poly[223].Contains(lat, lng) {
					return 193
				}
				if tzpolygon.Poly[224].Contains(lat, lng) {
					return 197
				} else {
					return 171
				}
			}
		} else {
			if tzpolygon.Poly[225].Contains(lat, lng) {
				return 82
			}
			if tzpolygon.Poly[226].Contains(lat, lng) {
				return 171
			}
			if tzpolygon.Poly[227].Contains(lat, lng) {
				return 199
			} else {
				return 174
			}
		}
	} else if lat < 62.989698 {
		if lng < -81.645224 {
			if lat < 56.187094 {
				if lng < -85.072612 {
					if tzpolygon.Poly[228].Contains(lat, lng) {
						return 193
					} else {
						return 171
					}
				} else if lat < 52.785792 {
					if tzpolygon.Poly[229].Contains(lat, lng) {
						return 126
					} else {
						return 193
					}
				} else {
					if tzpolygon.Poly[230].Contains(lat, lng) {
						return 126
					}
					if tzpolygon.Poly[231].Contains(lat, lng) {
						return 171
					} else {
						return 193
					}
				}
			} else {
				if tzpolygon.Poly[232].Contains(lat, lng) {
					return 126
				}
				if tzpolygon.Poly[233].Contains(lat, lng) {
					return 171
				}
				if tzpolygon.Poly[234].Contains(lat, lng) {
					return 193
				} else {
					return 72
				}
			}
		} else if lat < 56.187094 {
			if lng < -78.217837 {
				if lat < 52.785792 {
					if lng < -79.931531 {
						if tzpolygon.Poly[235].Contains(lat, lng) {
							return 193
						} else {
							return 126
						}
					} else if lat < 51.085141 {
						return 193
					} else if lng < -79.074684 {
						if tzpolygon.Poly[236].Contains(lat, lng) {
							return 193
						} else {
							return 126
						}
					} else {
						if tzpolygon.Poly[237].Contains(lat, lng) {
							return 126
						} else {
							return 193
						}
					}
				} else if lng < -79.931531 {
					return 126
				} else if lat < 54.486443 {
					if lng < -79.074684 {
						if tzpolygon.Poly[238].Contains(lat, lng) {
							return 193
						}
						if tzpolygon.Poly[239].Contains(lat, lng) {
							return 193
						}
						if tzpolygon.Poly[240].Contains(lat, lng) {
							return 193
						}
						if tzpolygon.Poly[241].Contains(lat, lng) {
							return 193
						}
						if tzpolygon.Poly[242].Contains(lat, lng) {
							return 193
						}
						if tzpolygon.Poly[243].Contains(lat, lng) {
							return 193
						}
						if tzpolygon.Poly[244].Contains(lat, lng) {
							return 193
						}
						if tzpolygon.Poly[245].Contains(lat, lng) {
							return 193
						}
						if tzpolygon.Poly[246].Contains(lat, lng) {
							return 193
						}
						if tzpolygon.Poly[247].Contains(lat, lng) {
							return 193
						} else {
							return 126
						}
					} else if lat < 53.636117 {
						if tzpolygon.Poly[248].Contains(lat, lng) {
							return 193
						} else {
							return 126
						}
					} else {
						if tzpolygon.Poly[249].Contains(lat, lng) {
							return 126
						}
						if tzpolygon.Poly[250].Contains(lat, lng) {
							return 126
						}
						if tzpolygon.Poly[251].Contains(lat, lng) {
							return 126
						}
						if tzpolygon.Poly[252].Contains(lat, lng) {
							return 126
						}
						if tzpolygon.Poly[253].Contains(lat, lng) {
							return 126
						}
						if tzpolygon.Poly[254].Contains(lat, lng) {
							return 126
						}
						if tzpolygon.Poly[255].Contains(lat, lng) {
							return 126
						}
						if tzpolygon.Poly[256].Contains(lat, lng) {
							return 126
						}
						if tzpolygon.Poly[257].Contains(lat, lng) {
							return 126
						} else {
							return 193
						}
					}
				} else {
					if tzpolygon.Poly[258].Contains(lat, lng) {
						return 193
					} else {
						return 126
					}
				}
			} else {
				if tzpolygon.Poly[259].Contains(lat, lng) {
					return 126
				} else {
					return 193
				}
			}
		} else if lng < -78.217837 {
			if tzpolygon.Poly[260].Contains(lat, lng) {
				return 193
			}
			if tzpolygon.Poly[261].Contains(lat, lng) {
				return 193
			} else {
				return 126
			}
		} else if lat < 59.588396 {
			if tzpolygon.Poly[262].Contains(lat, lng) {
				return 193
			} else {
				return 126
			}
		} else if lng < -76.504143 {
			if lat < 61.289047 {
				if tzpolygon.Poly[263].Contains(lat, lng) {
					return 193
				} else {
					return 126
				}
			} else {
				if tzpolygon.Poly[264].Contains(lat, lng) {
					return 193
				} else {
					return 126
				}
			}
		} else {
			if tzpolygon.Poly[265].Contains(lat, lng) {
				return 193
			} else {
				return 126
			}
		}
	} else if lat < 73.157443 {
		if lng < -81.645224 {
			if lat < 68.073571 {
				if lng < -85.072612 {
					if lat < 65.531634 {
						if tzpolygon.Poly[266].Contains(lat, lng) {
							return 72
						} else {
							return 171
						}
					} else {
						if tzpolygon.Poly[267].Contains(lat, lng) {
							return 72
						}
						if tzpolygon.Poly[268].Contains(lat, lng) {
							return 72
						} else {
							return 171
						}
					}
				} else if lat < 65.531634 {
					if lng < -83.358918 {
						if lat < 64.260666 {
							if tzpolygon.Poly[269].Contains(lat, lng) {
								return 126
							}
							if tzpolygon.Poly[270].Contains(lat, lng) {
								return 171
							} else {
								return 72
							}
						} else {
							if tzpolygon.Poly[271].Contains(lat, lng) {
								return 126
							}
							if tzpolygon.Poly[272].Contains(lat, lng) {
								return 171
							} else {
								return 72
							}
						}
					} else if lat < 64.260666 {
						if tzpolygon.Poly[273].Contains(lat, lng) {
							return 72
						} else {
							return 126
						}
					} else {
						if tzpolygon.Poly[274].Contains(lat, lng) {
							return 72
						} else {
							return 126
						}
					}
				} else {
					if tzpolygon.Poly[275].Contains(lat, lng) {
						return 72
					}
					if tzpolygon.Poly[276].Contains(lat, lng) {
						return 72
					}
					if tzpolygon.Poly[277].Contains(lat, lng) {
						return 171
					}
					if tzpolygon.Poly[278].Contains(lat, lng) {
						return 171
					} else {
						return 126
					}
				}
			} else {
				if tzpolygon.Poly[279].Contains(lat, lng) {
					return 171
				} else {
					return 126
				}
			}
		} else {
			if tzpolygon.Poly[280].Contains(lat, lng) {
				return 72
			}
			if tzpolygon.Poly[281].Contains(lat, lng) {
				return 72
			} else {
				return 126
			}
		}
	} else {
		if tzpolygon.Poly[282].Contains(lat, lng) {
			return 171
		} else {
			return 126
		}
	}
}
