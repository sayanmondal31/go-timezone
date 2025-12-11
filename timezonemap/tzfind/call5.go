package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call5(lat, lng float64) int {
	if lat < 37.958689 {
		if lng < -92.524388 {
			if lng < -154.592785 {
				if lng < -177.116176 {
					return 410
				} else {
					return 404
				}
			} else {
				return call1(lat, lng)
			}
		} else if lat < 18.851981 {
			if lng < -82.172962 {
				if lng < -87.101885 {
					if lat < 16.298406 {
						if lng < -90.424127 {
							if lat < 16.259052 {
								if tzpolygon.Poly[363].Contains(lat, lng) {
									return 147
								} else {
									return 111
								}
							} else {
								if tzpolygon.Poly[364].Contains(lat, lng) {
									return 111
								} else {
									return 147
								}
							}
						} else if lat < 14.277527 {
							if lng < -88.763006 {
								if tzpolygon.Poly[365].Contains(lat, lng) {
									return 111
								}
								if tzpolygon.Poly[366].Contains(lat, lng) {
									return 189
								} else {
									return 102
								}
							} else {
								if tzpolygon.Poly[367].Contains(lat, lng) {
									return 102
								}
								if tzpolygon.Poly[368].Contains(lat, lng) {
									return 137
								} else {
									return 189
								}
							}
						} else if lng < -88.763006 {
							if lat < 15.287966 {
								if tzpolygon.Poly[369].Contains(lat, lng) {
									return 102
								}
								if tzpolygon.Poly[370].Contains(lat, lng) {
									return 189
								} else {
									return 111
								}
							} else {
								if tzpolygon.Poly[371].Contains(lat, lng) {
									return 77
								} else {
									return 111
								}
							}
						} else {
							if tzpolygon.Poly[372].Contains(lat, lng) {
								return 77
							}
							if tzpolygon.Poly[373].Contains(lat, lng) {
								return 111
							} else {
								return 189
							}
						}
					} else if lng < -90.371441 {
						if lat < 17.575193 {
							if tzpolygon.Poly[374].Contains(lat, lng) {
								return 111
							} else {
								return 147
							}
						} else {
							if tzpolygon.Poly[375].Contains(lat, lng) {
								return 111
							}
							if tzpolygon.Poly[376].Contains(lat, lng) {
								return 147
							} else {
								return 145
							}
						}
					} else if lng < -88.736663 {
						if tzpolygon.Poly[377].Contains(lat, lng) {
							return 77
						}
						if tzpolygon.Poly[378].Contains(lat, lng) {
							return 111
						}
						if tzpolygon.Poly[379].Contains(lat, lng) {
							return 145
						} else {
							return 84
						}
					} else {
						if tzpolygon.Poly[380].Contains(lat, lng) {
							return 84
						} else {
							return 77
						}
					}
				} else if lat < 15.033118 {
					if lat < 12.408226 {
						return 137
					} else if lng < -83.042535 {
						if lng < -85.072210 {
							if lat < 13.720672 {
								if tzpolygon.Poly[381].Contains(lat, lng) {
									return 189
								} else {
									return 137
								}
							} else if lng < -86.087047 {
								if tzpolygon.Poly[382].Contains(lat, lng) {
									return 137
								} else {
									return 189
								}
							} else {
								if tzpolygon.Poly[383].Contains(lat, lng) {
									return 189
								} else {
									return 137
								}
							}
						} else if lat < 13.720672 {
							return 137
						} else if lng < -84.057372 {
							if tzpolygon.Poly[384].Contains(lat, lng) {
								return 189
							} else {
								return 137
							}
						} else {
							if tzpolygon.Poly[385].Contains(lat, lng) {
								return 189
							} else {
								return 137
							}
						}
					} else if lat < 14.688147 {
						return 137
					} else {
						return 189
					}
				} else {
					return 189
				}
			} else if lat < 16.057127 {
				return 80
			} else if lng < -75.496288 {
				return 127
			} else {
				return 165
			}
		} else if lng < -86.493266 {
			if lat < 21.830571 {
				if lng < -91.750739 {
					return 145
				} else if lng < -89.122003 {
					if tzpolygon.Poly[386].Contains(lat, lng) {
						return 84
					}
					if tzpolygon.Poly[387].Contains(lat, lng) {
						return 84
					} else {
						return 145
					}
				} else {
					if tzpolygon.Poly[388].Contains(lat, lng) {
						return 145
					}
					if tzpolygon.Poly[389].Contains(lat, lng) {
						return 145
					} else {
						return 84
					}
				}
			} else if lat < 22.783270 {
				return 145
			} else {
				if tzpolygon.Poly[390].Contains(lat, lng) {
					return 121
				} else {
					return 88
				}
			}
		} else if lat < 23.481697 {
			if lat < 19.596903 {
				return 87
			} else if lat < 19.973824 {
				if lng < -79.511095 {
					return 87
				} else {
					if tzpolygon.Poly[391].Contains(lat, lng) {
						return 153
					} else {
						return 115
					}
				}
			} else {
				if tzpolygon.Poly[392].Contains(lat, lng) {
					return 152
				} else {
					return 115
				}
			}
		} else if lng < -84.575844 {
			if lat < 33.673127 {
				if lat < 31.530347 {
					if tzpolygon.Poly[393].Contains(lat, lng) {
						return 88
					} else {
						return 153
					}
				} else {
					if tzpolygon.Poly[394].Contains(lat, lng) {
						return 153
					} else {
						return 88
					}
				}
			} else if lat < 35.815908 {
				if tzpolygon.Poly[395].Contains(lat, lng) {
					return 153
				} else {
					return 88
				}
			} else if lat < 36.887299 {
				if tzpolygon.Poly[396].Contains(lat, lng) {
					return 88
				}
				if tzpolygon.Poly[397].Contains(lat, lng) {
					return 130
				} else {
					return 153
				}
			} else {
				if tzpolygon.Poly[398].Contains(lat, lng) {
					return 88
				}
				if tzpolygon.Poly[399].Contains(lat, lng) {
					return 130
				}
				if tzpolygon.Poly[400].Contains(lat, lng) {
					return 130
				} else {
					return 153
				}
			}
		} else if lng < -82.585009 {
			return 153
		} else {
			if tzpolygon.Poly[401].Contains(lat, lng) {
				return 152
			} else {
				return 153
			}
		}
	} else if lng < -108.824497 {
		if lng < -141.000000 {
			if lat < 57.465233 {
				if lng < -162.000000 {
					if lng < -171.954674 {
						return 53
					} else if lat < 53.299009 {
						if tzpolygon.Poly[402].Contains(lat, lng) {
							return 155
						} else {
							return 53
						}
					} else {
						return 155
					}
				} else {
					return 54
				}
			} else if lng < -174.939411 {
				return 215
			} else if lng < -162.000000 {
				if lat < 64.008111 {
					return 155
				} else if lng < -168.924586 {
					if tzpolygon.Poly[403].Contains(lat, lng) {
						return 155
					} else {
						return 215
					}
				} else {
					return 155
				}
			} else if lng < -145.834392 {
				return 54
			} else {
				if tzpolygon.Poly[404].Contains(lat, lng) {
					return 196
				} else {
					return 54
				}
			}
		} else if lng < -129.974167 {
			if lat < 60.352505 {
				if lat < 55.300967 {
					if lat < 54.456000 {
						return 195
					} else {
						if tzpolygon.Poly[405].Contains(lat, lng) {
							return 146
						}
						if tzpolygon.Poly[406].Contains(lat, lng) {
							return 195
						}
						if tzpolygon.Poly[407].Contains(lat, lng) {
							return 195
						} else {
							return 181
						}
					}
				} else if lat < 59.798041 {
					if lng < -135.487083 {
						if tzpolygon.Poly[408].Contains(lat, lng) {
							return 181
						}
						if tzpolygon.Poly[409].Contains(lat, lng) {
							return 195
						}
						if tzpolygon.Poly[410].Contains(lat, lng) {
							return 198
						} else {
							return 128
						}
					} else if lng < -132.730625 {
						if lat < 57.549504 {
							if tzpolygon.Poly[411].Contains(lat, lng) {
								return 128
							} else {
								return 181
							}
						} else {
							if tzpolygon.Poly[412].Contains(lat, lng) {
								return 181
							}
							if tzpolygon.Poly[413].Contains(lat, lng) {
								return 195
							}
							if tzpolygon.Poly[414].Contains(lat, lng) {
								return 195
							} else {
								return 128
							}
						}
					} else {
						if tzpolygon.Poly[415].Contains(lat, lng) {
							return 128
						}
						if tzpolygon.Poly[416].Contains(lat, lng) {
							return 195
						} else {
							return 181
						}
					}
				} else {
					if tzpolygon.Poly[417].Contains(lat, lng) {
						return 195
					}
					if tzpolygon.Poly[418].Contains(lat, lng) {
						return 198
					} else {
						return 196
					}
				}
			} else if lat < 63.588796 {
				if lat < 63.337384 {
					if tzpolygon.Poly[419].Contains(lat, lng) {
						return 199
					} else {
						return 196
					}
				} else {
					if tzpolygon.Poly[420].Contains(lat, lng) {
						return 199
					} else {
						return 196
					}
				}
			} else if lng < -139.277500 {
				if tzpolygon.Poly[421].Contains(lat, lng) {
					return 196
				} else {
					return 95
				}
			} else if lng < -134.625833 {
				if tzpolygon.Poly[422].Contains(lat, lng) {
					return 199
				} else {
					return 196
				}
			} else if lat < 67.027228 {
				if lng < -132.300000 {
					if lat < 65.308012 {
						if tzpolygon.Poly[423].Contains(lat, lng) {
							return 199
						} else {
							return 196
						}
					} else if lng < -133.462917 {
						if tzpolygon.Poly[424].Contains(lat, lng) {
							return 199
						} else {
							return 196
						}
					} else {
						if tzpolygon.Poly[425].Contains(lat, lng) {
							return 196
						} else {
							return 199
						}
					}
				} else if lat < 65.308012 {
					if tzpolygon.Poly[426].Contains(lat, lng) {
						return 199
					} else {
						return 196
					}
				} else {
					if tzpolygon.Poly[427].Contains(lat, lng) {
						return 196
					}
					if tzpolygon.Poly[428].Contains(lat, lng) {
						return 196
					} else {
						return 199
					}
				}
			} else {
				if tzpolygon.Poly[429].Contains(lat, lng) {
					return 125
				} else {
					return 199
				}
			}
		} else {
			return call2(lat, lng)
		}
	} else {
		return call4(lat, lng)
	}
}
