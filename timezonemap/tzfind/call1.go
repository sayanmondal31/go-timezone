package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call1(lat, lng float64) int {
	if lng < -109.999802 {
		if lat < 19.534042 {
			return 147
		} else if lat < 32.494077 {
			if lat < 28.000000 {
				if lng < -115.528715 {
					return 142
				} else {
					if tzpolygon.Poly[92].Contains(lat, lng) {
						return 116
					} else {
						return 142
					}
				}
			} else if lng < -117.990989 {
				return 192
			} else {
				if tzpolygon.Poly[93].Contains(lat, lng) {
					return 116
				}
				if tzpolygon.Poly[94].Contains(lat, lng) {
					return 164
				} else {
					return 192
				}
			}
		} else if lng < -111.320808 {
			if lng < -117.338623 {
				if tzpolygon.Poly[95].Contains(lat, lng) {
					return 192
				} else {
					return 134
				}
			} else if lng < -114.329716 {
				if lat < 35.226383 {
					if lng < -115.834170 {
						if tzpolygon.Poly[96].Contains(lat, lng) {
							return 192
						} else {
							return 134
						}
					} else if lat < 33.860230 {
						if tzpolygon.Poly[97].Contains(lat, lng) {
							return 134
						}
						if tzpolygon.Poly[98].Contains(lat, lng) {
							return 192
						} else {
							return 164
						}
					} else {
						if tzpolygon.Poly[99].Contains(lat, lng) {
							return 164
						}
						if tzpolygon.Poly[100].Contains(lat, lng) {
							return 164
						} else {
							return 134
						}
					}
				} else {
					if tzpolygon.Poly[101].Contains(lat, lng) {
						return 164
					} else {
						return 134
					}
				}
			} else if lat < 35.226383 {
				if tzpolygon.Poly[102].Contains(lat, lng) {
					return 134
				} else {
					return 164
				}
			} else if lng < -112.825262 {
				if tzpolygon.Poly[103].Contains(lat, lng) {
					return 97
				}
				if tzpolygon.Poly[104].Contains(lat, lng) {
					return 134
				} else {
					return 164
				}
			} else {
				if tzpolygon.Poly[105].Contains(lat, lng) {
					return 164
				} else {
					return 97
				}
			}
		} else if lat < 36.430649 {
			if tzpolygon.Poly[106].Contains(lat, lng) {
				return 97
			}
			if tzpolygon.Poly[107].Contains(lat, lng) {
				return 97
			} else {
				return 164
			}
		} else {
			if tzpolygon.Poly[108].Contains(lat, lng) {
				return 164
			} else {
				return 97
			}
		}
	} else if lat < 25.125236 {
		if lng < -102.295513 {
			if lng < -109.196542 {
				return 142
			} else if lat < 21.436715 {
				if lng < -104.519534 {
					if lat < 20.163373 {
						return 147
					} else {
						if tzpolygon.Poly[109].Contains(lat, lng) {
							return 74
						}
						if tzpolygon.Poly[110].Contains(lat, lng) {
							return 147
						} else {
							return 142
						}
					}
				} else {
					if tzpolygon.Poly[111].Contains(lat, lng) {
						return 142
					} else {
						return 147
					}
				}
			} else if lng < -105.473049 {
				if lat < 23.280975 {
					if tzpolygon.Poly[112].Contains(lat, lng) {
						return 149
					} else {
						return 142
					}
				} else if lng < -107.061817 {
					if tzpolygon.Poly[113].Contains(lat, lng) {
						return 149
					} else {
						return 142
					}
				} else if lat < 24.203106 {
					if tzpolygon.Poly[114].Contains(lat, lng) {
						return 149
					} else {
						return 142
					}
				} else {
					if tzpolygon.Poly[115].Contains(lat, lng) {
						return 142
					} else {
						return 149
					}
				}
			} else if lat < 23.280975 {
				if lng < -103.884281 {
					if lat < 22.358845 {
						if tzpolygon.Poly[116].Contains(lat, lng) {
							return 147
						}
						if tzpolygon.Poly[117].Contains(lat, lng) {
							return 149
						} else {
							return 142
						}
					} else if lng < -104.678665 {
						if tzpolygon.Poly[118].Contains(lat, lng) {
							return 149
						} else {
							return 142
						}
					} else {
						if tzpolygon.Poly[119].Contains(lat, lng) {
							return 142
						}
						if tzpolygon.Poly[120].Contains(lat, lng) {
							return 142
						}
						if tzpolygon.Poly[121].Contains(lat, lng) {
							return 147
						} else {
							return 149
						}
					}
				} else {
					if tzpolygon.Poly[122].Contains(lat, lng) {
						return 142
					} else {
						return 147
					}
				}
			} else if lng < -103.884281 {
				if tzpolygon.Poly[123].Contains(lat, lng) {
					return 147
				} else {
					return 149
				}
			} else {
				if tzpolygon.Poly[124].Contains(lat, lng) {
					return 149
				} else {
					return 147
				}
			}
		} else if lat < 19.829871 {
			return 147
		} else if lng < -99.252157 {
			if lat < 22.477554 {
				if tzpolygon.Poly[125].Contains(lat, lng) {
					return 149
				} else {
					return 147
				}
			} else if lng < -100.773835 {
				if tzpolygon.Poly[126].Contains(lat, lng) {
					return 149
				} else {
					return 147
				}
			} else if lat < 23.801395 {
				if lng < -100.012996 {
					if tzpolygon.Poly[127].Contains(lat, lng) {
						return 149
					}
					if tzpolygon.Poly[128].Contains(lat, lng) {
						return 149
					} else {
						return 147
					}
				} else {
					if tzpolygon.Poly[129].Contains(lat, lng) {
						return 147
					}
					if tzpolygon.Poly[130].Contains(lat, lng) {
						return 147
					} else {
						return 149
					}
				}
			} else {
				if tzpolygon.Poly[131].Contains(lat, lng) {
					return 147
				} else {
					return 149
				}
			}
		} else {
			if tzpolygon.Poly[132].Contains(lat, lng) {
				return 141
			}
			if tzpolygon.Poly[133].Contains(lat, lng) {
				return 149
			} else {
				return 147
			}
		}
	} else if lng < -101.262095 {
		return call0(lat, lng)
	} else if lat < 31.541963 {
		if lng < -96.893242 {
			if lat < 28.333599 {
				if lng < -99.077668 {
					if lat < 26.729418 {
						if tzpolygon.Poly[134].Contains(lat, lng) {
							return 88
						}
						if tzpolygon.Poly[135].Contains(lat, lng) {
							return 149
						} else {
							return 141
						}
					} else if lng < -100.169882 {
						if tzpolygon.Poly[136].Contains(lat, lng) {
							return 88
						}
						if tzpolygon.Poly[137].Contains(lat, lng) {
							return 149
						} else {
							return 141
						}
					} else if lat < 27.531508 {
						if tzpolygon.Poly[138].Contains(lat, lng) {
							return 88
						}
						if tzpolygon.Poly[139].Contains(lat, lng) {
							return 149
						} else {
							return 141
						}
					} else {
						if tzpolygon.Poly[140].Contains(lat, lng) {
							return 141
						} else {
							return 88
						}
					}
				} else if lat < 26.729418 {
					if lng < -97.999794 {
						if lat < 25.927327 {
							if tzpolygon.Poly[141].Contains(lat, lng) {
								return 141
							} else {
								return 149
							}
						} else {
							if tzpolygon.Poly[142].Contains(lat, lng) {
								return 88
							}
							if tzpolygon.Poly[143].Contains(lat, lng) {
								return 149
							} else {
								return 141
							}
						}
					} else {
						if tzpolygon.Poly[144].Contains(lat, lng) {
							return 88
						}
						if tzpolygon.Poly[145].Contains(lat, lng) {
							return 149
						} else {
							return 141
						}
					}
				} else {
					return 88
				}
			} else {
				if tzpolygon.Poly[146].Contains(lat, lng) {
					return 88
				}
				if tzpolygon.Poly[147].Contains(lat, lng) {
					return 149
				} else {
					return 141
				}
			}
		} else {
			return 88
		}
	} else {
		return 88
	}
}
