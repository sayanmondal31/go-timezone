package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call4(lat, lng float64) int {
	if lat < 47.575298 {
		if lng < -100.260872 {
			if lng < -102.432684 {
				if lng < -103.434273 {
					if tzpolygon.Poly[283].Contains(lat, lng) {
						return 88
					} else {
						return 97
					}
				} else if lng < -103.093448 {
					if tzpolygon.Poly[284].Contains(lat, lng) {
						return 88
					} else {
						return 97
					}
				} else {
					if tzpolygon.Poly[285].Contains(lat, lng) {
						return 88
					} else {
						return 97
					}
				}
			} else if lat < 42.766993 {
				if tzpolygon.Poly[286].Contains(lat, lng) {
					return 97
				} else {
					return 88
				}
			} else if lat < 45.171146 {
				if tzpolygon.Poly[287].Contains(lat, lng) {
					return 97
				} else {
					return 88
				}
			} else if lat < 46.373222 {
				if tzpolygon.Poly[288].Contains(lat, lng) {
					return 88
				}
				if tzpolygon.Poly[289].Contains(lat, lng) {
					return 159
				} else {
					return 97
				}
			} else if lng < -101.346778 {
				if tzpolygon.Poly[290].Contains(lat, lng) {
					return 88
				}
				if tzpolygon.Poly[291].Contains(lat, lng) {
					return 97
				}
				if tzpolygon.Poly[292].Contains(lat, lng) {
					return 158
				}
				if tzpolygon.Poly[293].Contains(lat, lng) {
					return 159
				} else {
					return 157
				}
			} else {
				if tzpolygon.Poly[294].Contains(lat, lng) {
					return 97
				}
				if tzpolygon.Poly[295].Contains(lat, lng) {
					return 157
				}
				if tzpolygon.Poly[296].Contains(lat, lng) {
					return 158
				}
				if tzpolygon.Poly[297].Contains(lat, lng) {
					return 159
				} else {
					return 88
				}
			}
		} else if lat < 38.929415 {
			if lng < -86.679886 {
				if lng < -93.470379 {
					return 88
				} else if lng < -90.075132 {
					return 88
				} else if lng < -88.377509 {
					return 88
				} else if lng < -87.528698 {
					if tzpolygon.Poly[298].Contains(lat, lng) {
						return 123
					}
					if tzpolygon.Poly[299].Contains(lat, lng) {
						return 123
					} else {
						return 88
					}
				} else if lat < 38.444052 {
					if tzpolygon.Poly[300].Contains(lat, lng) {
						return 117
					}
					if tzpolygon.Poly[301].Contains(lat, lng) {
						return 119
					}
					if tzpolygon.Poly[302].Contains(lat, lng) {
						return 120
					}
					if tzpolygon.Poly[303].Contains(lat, lng) {
						return 121
					}
					if tzpolygon.Poly[304].Contains(lat, lng) {
						return 123
					} else {
						return 88
					}
				} else {
					if tzpolygon.Poly[305].Contains(lat, lng) {
						return 88
					}
					if tzpolygon.Poly[306].Contains(lat, lng) {
						return 88
					}
					if tzpolygon.Poly[307].Contains(lat, lng) {
						return 88
					}
					if tzpolygon.Poly[308].Contains(lat, lng) {
						return 117
					}
					if tzpolygon.Poly[309].Contains(lat, lng) {
						return 120
					} else {
						return 123
					}
				}
			} else if lng < -85.405100 {
				if lng < -86.042493 {
					if lat < 38.444045 {
						if lng < -86.361189 {
							if tzpolygon.Poly[310].Contains(lat, lng) {
								return 88
							}
							if tzpolygon.Poly[311].Contains(lat, lng) {
								return 117
							}
							if tzpolygon.Poly[312].Contains(lat, lng) {
								return 121
							}
							if tzpolygon.Poly[313].Contains(lat, lng) {
								return 153
							}
							if tzpolygon.Poly[314].Contains(lat, lng) {
								return 153
							} else {
								return 119
							}
						} else {
							if tzpolygon.Poly[315].Contains(lat, lng) {
								return 117
							}
							if tzpolygon.Poly[316].Contains(lat, lng) {
								return 129
							}
							if tzpolygon.Poly[317].Contains(lat, lng) {
								return 153
							} else {
								return 119
							}
						}
					} else {
						return 117
					}
				} else {
					if tzpolygon.Poly[318].Contains(lat, lng) {
						return 117
					}
					if tzpolygon.Poly[319].Contains(lat, lng) {
						return 153
					}
					if tzpolygon.Poly[320].Contains(lat, lng) {
						return 153
					} else {
						return 129
					}
				}
			} else {
				if tzpolygon.Poly[321].Contains(lat, lng) {
					return 117
				}
				if tzpolygon.Poly[322].Contains(lat, lng) {
					return 122
				} else {
					return 153
				}
			}
		} else if lat < 41.433800 {
			if lng < -86.466347 {
				if tzpolygon.Poly[323].Contains(lat, lng) {
					return 117
				}
				if tzpolygon.Poly[324].Contains(lat, lng) {
					return 118
				}
				if tzpolygon.Poly[325].Contains(lat, lng) {
					return 124
				} else {
					return 88
				}
			} else {
				if tzpolygon.Poly[326].Contains(lat, lng) {
					return 153
				} else {
					return 117
				}
			}
		} else if lng < -87.263670 {
			if lng < -93.762271 {
				return 88
			} else if lng < -90.512970 {
				return 88
			} else if lat < 44.504549 {
				return 88
			} else if lng < -88.888320 {
				if tzpolygon.Poly[327].Contains(lat, lng) {
					return 88
				}
				if tzpolygon.Poly[328].Contains(lat, lng) {
					return 98
				} else {
					return 144
				}
			} else if lat < 46.039924 {
				if lng < -88.075995 {
					if tzpolygon.Poly[329].Contains(lat, lng) {
						return 144
					}
					if tzpolygon.Poly[330].Contains(lat, lng) {
						return 144
					} else {
						return 88
					}
				} else {
					if tzpolygon.Poly[331].Contains(lat, lng) {
						return 88
					}
					if tzpolygon.Poly[332].Contains(lat, lng) {
						return 88
					}
					if tzpolygon.Poly[333].Contains(lat, lng) {
						return 98
					}
					if tzpolygon.Poly[334].Contains(lat, lng) {
						return 98
					} else {
						return 144
					}
				}
			} else {
				if tzpolygon.Poly[335].Contains(lat, lng) {
					return 88
				}
				if tzpolygon.Poly[336].Contains(lat, lng) {
					return 144
				} else {
					return 98
				}
			}
		} else if lng < -81.027060 {
			if lng < -84.145365 {
				if tzpolygon.Poly[337].Contains(lat, lng) {
					return 88
				}
				if tzpolygon.Poly[338].Contains(lat, lng) {
					return 117
				}
				if tzpolygon.Poly[339].Contains(lat, lng) {
					return 153
				}
				if tzpolygon.Poly[340].Contains(lat, lng) {
					return 193
				} else {
					return 98
				}
			} else {
				if tzpolygon.Poly[341].Contains(lat, lng) {
					return 98
				}
				if tzpolygon.Poly[342].Contains(lat, lng) {
					return 98
				}
				if tzpolygon.Poly[343].Contains(lat, lng) {
					return 153
				} else {
					return 193
				}
			}
		} else {
			if tzpolygon.Poly[344].Contains(lat, lng) {
				return 193
			} else {
				return 153
			}
		}
	} else if lat < 49.384490 {
		if lng < -95.153150 {
			if lng < -102.711964 {
				if tzpolygon.Poly[345].Contains(lat, lng) {
					return 97
				}
				if tzpolygon.Poly[346].Contains(lat, lng) {
					return 97
				}
				if tzpolygon.Poly[347].Contains(lat, lng) {
					return 173
				} else {
					return 88
				}
			} else if lat < 47.615253 {
				if lng < -102.250025 {
					if tzpolygon.Poly[348].Contains(lat, lng) {
						return 97
					} else {
						return 88
					}
				} else {
					if tzpolygon.Poly[349].Contains(lat, lng) {
						return 97
					} else {
						return 88
					}
				}
			} else {
				if tzpolygon.Poly[350].Contains(lat, lng) {
					return 88
				}
				if tzpolygon.Poly[351].Contains(lat, lng) {
					return 197
				} else {
					return 173
				}
			}
		} else if lng < -90.000000 {
			if lng < -92.576575 {
				if tzpolygon.Poly[352].Contains(lat, lng) {
					return 88
				}
				if tzpolygon.Poly[353].Contains(lat, lng) {
					return 170
				} else {
					return 197
				}
			} else if lng < -91.288287 {
				if tzpolygon.Poly[354].Contains(lat, lng) {
					return 88
				}
				if tzpolygon.Poly[355].Contains(lat, lng) {
					return 197
				} else {
					return 72
				}
			} else {
				if tzpolygon.Poly[356].Contains(lat, lng) {
					return 88
				}
				if tzpolygon.Poly[357].Contains(lat, lng) {
					return 193
				}
				if tzpolygon.Poly[358].Contains(lat, lng) {
					return 197
				} else {
					return 72
				}
			}
		} else if lat < 48.515693 {
			if tzpolygon.Poly[359].Contains(lat, lng) {
				return 88
			}
			if tzpolygon.Poly[360].Contains(lat, lng) {
				return 98
			}
			if tzpolygon.Poly[361].Contains(lat, lng) {
				return 191
			} else {
				return 193
			}
		} else {
			if tzpolygon.Poly[362].Contains(lat, lng) {
				return 193
			} else {
				return 154
			}
		}
	} else {
		return call3(lat, lng)
	}
}
