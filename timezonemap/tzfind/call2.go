package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call2(lat, lng float64) int {
	if lat < 53.016461 {
		if lng < -111.043564 {
			if lat < 46.037723 {
				if lng < -117.975222 {
					if tzpolygon.Poly[148].Contains(lat, lng) {
						return 81
					} else {
						return 134
					}
				} else if lat < 41.998206 {
					if tzpolygon.Poly[149].Contains(lat, lng) {
						return 81
					}
					if tzpolygon.Poly[150].Contains(lat, lng) {
						return 97
					} else {
						return 134
					}
				} else if lng < -114.509393 {
					if lat < 44.017964 {
						if tzpolygon.Poly[151].Contains(lat, lng) {
							return 134
						} else {
							return 81
						}
					} else if lng < -116.242308 {
						if lat < 45.027844 {
							if tzpolygon.Poly[152].Contains(lat, lng) {
								return 134
							} else {
								return 81
							}
						} else {
							if tzpolygon.Poly[153].Contains(lat, lng) {
								return 81
							} else {
								return 134
							}
						}
					} else {
						if tzpolygon.Poly[154].Contains(lat, lng) {
							return 81
						}
						if tzpolygon.Poly[155].Contains(lat, lng) {
							return 97
						}
						if tzpolygon.Poly[156].Contains(lat, lng) {
							return 97
						} else {
							return 134
						}
					}
				} else if lat < 44.017964 {
					if tzpolygon.Poly[157].Contains(lat, lng) {
						return 97
					} else {
						return 81
					}
				} else if lng < -112.776478 {
					if lat < 45.027844 {
						if tzpolygon.Poly[158].Contains(lat, lng) {
							return 97
						} else {
							return 81
						}
					} else {
						if tzpolygon.Poly[159].Contains(lat, lng) {
							return 81
						}
						if tzpolygon.Poly[160].Contains(lat, lng) {
							return 134
						}
						if tzpolygon.Poly[161].Contains(lat, lng) {
							return 134
						} else {
							return 97
						}
					}
				} else {
					if tzpolygon.Poly[162].Contains(lat, lng) {
						return 81
					} else {
						return 97
					}
				}
			} else if lng < -120.508865 {
				if tzpolygon.Poly[163].Contains(lat, lng) {
					return 134
				} else {
					return 195
				}
			} else if lng < -115.776215 {
				if lat < 49.527092 {
					if lng < -118.142540 {
						if tzpolygon.Poly[164].Contains(lat, lng) {
							return 195
						} else {
							return 134
						}
					} else if lat < 47.782407 {
						if tzpolygon.Poly[165].Contains(lat, lng) {
							return 97
						} else {
							return 134
						}
					} else {
						if tzpolygon.Poly[166].Contains(lat, lng) {
							return 97
						}
						if tzpolygon.Poly[167].Contains(lat, lng) {
							return 100
						}
						if tzpolygon.Poly[168].Contains(lat, lng) {
							return 100
						}
						if tzpolygon.Poly[169].Contains(lat, lng) {
							return 134
						}
						if tzpolygon.Poly[170].Contains(lat, lng) {
							return 195
						} else {
							return 91
						}
					}
				} else if lng < -118.142540 {
					if tzpolygon.Poly[171].Contains(lat, lng) {
						return 100
					}
					if tzpolygon.Poly[172].Contains(lat, lng) {
						return 100
					} else {
						return 195
					}
				} else if lat < 51.271777 {
					if lng < -116.959377 {
						if tzpolygon.Poly[173].Contains(lat, lng) {
							return 100
						} else {
							return 195
						}
					} else {
						if tzpolygon.Poly[174].Contains(lat, lng) {
							return 91
						}
						if tzpolygon.Poly[175].Contains(lat, lng) {
							return 91
						}
						if tzpolygon.Poly[176].Contains(lat, lng) {
							return 195
						} else {
							return 100
						}
					}
				} else {
					if tzpolygon.Poly[177].Contains(lat, lng) {
						return 195
					}
					if tzpolygon.Poly[178].Contains(lat, lng) {
						return 195
					} else {
						return 100
					}
				}
			} else {
				if tzpolygon.Poly[179].Contains(lat, lng) {
					return 100
				}
				if tzpolygon.Poly[180].Contains(lat, lng) {
					return 134
				} else {
					return 97
				}
			}
		} else {
			if tzpolygon.Poly[181].Contains(lat, lng) {
				return 97
			}
			if tzpolygon.Poly[182].Contains(lat, lng) {
				return 173
			} else {
				return 100
			}
		}
	} else if lat < 63.201980 {
		if lng < -129.932869 {
			if lat < 60.001555 {
				if tzpolygon.Poly[183].Contains(lat, lng) {
					return 196
				} else {
					return 195
				}
			} else {
				if tzpolygon.Poly[184].Contains(lat, lng) {
					return 199
				} else {
					return 196
				}
			}
		} else if lng < -118.648599 {
			if lat < 58.000000 {
				if lng < -124.290734 {
					if tzpolygon.Poly[185].Contains(lat, lng) {
						return 96
					} else {
						return 195
					}
				} else if lng < -121.469667 {
					if lat < 55.508230 {
						if tzpolygon.Poly[186].Contains(lat, lng) {
							return 96
						} else {
							return 195
						}
					} else if lng < -122.880200 {
						if lat < 56.754115 {
							if tzpolygon.Poly[187].Contains(lat, lng) {
								return 195
							} else {
								return 96
							}
						} else {
							if tzpolygon.Poly[188].Contains(lat, lng) {
								return 195
							} else {
								return 96
							}
						}
					} else {
						return 96
					}
				} else if lat < 55.508230 {
					if lng < -120.059133 {
						if tzpolygon.Poly[189].Contains(lat, lng) {
							return 195
						} else {
							return 96
						}
					} else {
						if tzpolygon.Poly[190].Contains(lat, lng) {
							return 96
						}
						if tzpolygon.Poly[191].Contains(lat, lng) {
							return 100
						} else {
							return 195
						}
					}
				} else {
					if tzpolygon.Poly[192].Contains(lat, lng) {
						return 100
					} else {
						return 96
					}
				}
			} else if lng < -124.290734 {
				if lng < -127.111802 {
					if lat < 60.600990 {
						if tzpolygon.Poly[193].Contains(lat, lng) {
							return 103
						}
						if tzpolygon.Poly[194].Contains(lat, lng) {
							return 196
						} else {
							return 195
						}
					} else if lng < -128.522335 {
						if tzpolygon.Poly[195].Contains(lat, lng) {
							return 199
						} else {
							return 196
						}
					} else {
						if tzpolygon.Poly[196].Contains(lat, lng) {
							return 199
						}
						if tzpolygon.Poly[197].Contains(lat, lng) {
							return 199
						} else {
							return 196
						}
					}
				} else if lat < 60.600990 {
					if lng < -125.701268 {
						if tzpolygon.Poly[198].Contains(lat, lng) {
							return 195
						}
						if tzpolygon.Poly[199].Contains(lat, lng) {
							return 196
						} else {
							return 103
						}
					} else {
						if tzpolygon.Poly[200].Contains(lat, lng) {
							return 195
						}
						if tzpolygon.Poly[201].Contains(lat, lng) {
							return 196
						}
						if tzpolygon.Poly[202].Contains(lat, lng) {
							return 199
						} else {
							return 103
						}
					}
				} else if lng < -125.701268 {
					if tzpolygon.Poly[203].Contains(lat, lng) {
						return 199
					} else {
						return 196
					}
				} else {
					if tzpolygon.Poly[204].Contains(lat, lng) {
						return 199
					} else {
						return 196
					}
				}
			} else {
				if tzpolygon.Poly[205].Contains(lat, lng) {
					return 100
				}
				if tzpolygon.Poly[206].Contains(lat, lng) {
					return 103
				}
				if tzpolygon.Poly[207].Contains(lat, lng) {
					return 196
				} else {
					return 199
				}
			}
		} else {
			if tzpolygon.Poly[208].Contains(lat, lng) {
				return 173
			}
			if tzpolygon.Poly[209].Contains(lat, lng) {
				return 199
			} else {
				return 100
			}
		}
	} else if lng < -129.812706 {
		if lat < 63.573302 {
			if tzpolygon.Poly[210].Contains(lat, lng) {
				return 196
			} else {
				return 199
			}
		} else {
			if tzpolygon.Poly[211].Contains(lat, lng) {
				return 196
			} else {
				return 199
			}
		}
	} else {
		if tzpolygon.Poly[212].Contains(lat, lng) {
			return 82
		} else {
			return 199
		}
	}
}
