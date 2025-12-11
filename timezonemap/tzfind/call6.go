package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call6(lat, lng float64) int {
	if lng < -62.609179 {
		if lat < -41.992126 {
			if lng < -69.048916 {
				if lng < -71.919683 {
					if tzpolygon.Poly[430].Contains(lat, lng) {
						return 60
					}
					if tzpolygon.Poly[431].Contains(lat, lng) {
						return 60
					}
					if tzpolygon.Poly[432].Contains(lat, lng) {
						return 60
					}
					if tzpolygon.Poly[433].Contains(lat, lng) {
						return 60
					} else {
						return 177
					}
				} else if lat < -43.996000 {
					if lng < -70.484300 {
						if lat < -44.997937 {
							if tzpolygon.Poly[434].Contains(lat, lng) {
								return 60
							} else {
								return 177
							}
						} else {
							if tzpolygon.Poly[435].Contains(lat, lng) {
								return 60
							} else {
								return 177
							}
						}
					} else {
						return 60
					}
				} else {
					if tzpolygon.Poly[436].Contains(lat, lng) {
						return 60
					}
					if tzpolygon.Poly[437].Contains(lat, lng) {
						return 66
					} else {
						return 177
					}
				}
			} else {
				if tzpolygon.Poly[438].Contains(lat, lng) {
					return 66
				} else {
					return 60
				}
			}
		} else if lng < -64.780716 {
			if lat < -35.192695 {
				if lng < -69.592084 {
					if lat < -38.592410 {
						if lng < -71.997768 {
							return 177
						} else if lat < -40.292268 {
							if tzpolygon.Poly[439].Contains(lat, lng) {
								return 66
							}
							if tzpolygon.Poly[440].Contains(lat, lng) {
								return 66
							} else {
								return 177
							}
						} else if lng < -70.794926 {
							if lat < -39.442339 {
								if tzpolygon.Poly[441].Contains(lat, lng) {
									return 177
								}
								if tzpolygon.Poly[442].Contains(lat, lng) {
									return 177
								} else {
									return 66
								}
							} else {
								if tzpolygon.Poly[443].Contains(lat, lng) {
									return 177
								} else {
									return 66
								}
							}
						} else {
							return 66
						}
					} else if lng < -71.900482 {
						return 177
					} else if lat < -36.892553 {
						if tzpolygon.Poly[444].Contains(lat, lng) {
							return 64
						}
						if tzpolygon.Poly[445].Contains(lat, lng) {
							return 177
						} else {
							return 66
						}
					} else if lng < -70.746283 {
						if tzpolygon.Poly[446].Contains(lat, lng) {
							return 66
						} else {
							return 177
						}
					} else if lat < -36.042624 {
						if tzpolygon.Poly[447].Contains(lat, lng) {
							return 64
						}
						if tzpolygon.Poly[448].Contains(lat, lng) {
							return 177
						} else {
							return 66
						}
					} else {
						if tzpolygon.Poly[449].Contains(lat, lng) {
							return 64
						} else {
							return 177
						}
					}
				} else {
					if tzpolygon.Poly[450].Contains(lat, lng) {
						return 66
					}
					if tzpolygon.Poly[451].Contains(lat, lng) {
						return 68
					} else {
						return 64
					}
				}
			} else if lng < -68.711575 {
				if lat < -31.792980 {
					if lng < -70.677005 {
						return 177
					} else if lat < -33.492837 {
						if tzpolygon.Poly[452].Contains(lat, lng) {
							return 177
						} else {
							return 64
						}
					} else if lng < -69.694290 {
						if lat < -32.642908 {
							if tzpolygon.Poly[453].Contains(lat, lng) {
								return 64
							} else {
								return 177
							}
						} else {
							if tzpolygon.Poly[454].Contains(lat, lng) {
								return 64
							}
							if tzpolygon.Poly[455].Contains(lat, lng) {
								return 64
							}
							if tzpolygon.Poly[456].Contains(lat, lng) {
								return 177
							} else {
								return 67
							}
						}
					} else {
						if tzpolygon.Poly[457].Contains(lat, lng) {
							return 64
						} else {
							return 67
						}
					}
				} else if lat < -30.093122 {
					if tzpolygon.Poly[458].Contains(lat, lng) {
						return 67
					} else {
						return 177
					}
				} else if lng < -70.265666 {
					return 177
				} else if lat < -29.243193 {
					if tzpolygon.Poly[459].Contains(lat, lng) {
						return 63
					}
					if tzpolygon.Poly[460].Contains(lat, lng) {
						return 177
					} else {
						return 67
					}
				} else {
					if tzpolygon.Poly[461].Contains(lat, lng) {
						return 63
					}
					if tzpolygon.Poly[462].Contains(lat, lng) {
						return 177
					} else {
						return 67
					}
				}
			} else if lat < -31.792980 {
				if lng < -66.746146 {
					if lat < -33.492837 {
						if tzpolygon.Poly[463].Contains(lat, lng) {
							return 68
						}
						if tzpolygon.Poly[464].Contains(lat, lng) {
							return 68
						} else {
							return 64
						}
					} else if lng < -67.728860 {
						if tzpolygon.Poly[465].Contains(lat, lng) {
							return 67
						} else {
							return 64
						}
					} else {
						if tzpolygon.Poly[466].Contains(lat, lng) {
							return 63
						}
						if tzpolygon.Poly[467].Contains(lat, lng) {
							return 64
						}
						if tzpolygon.Poly[468].Contains(lat, lng) {
							return 67
						} else {
							return 68
						}
					}
				} else if lat < -33.492837 {
					if tzpolygon.Poly[469].Contains(lat, lng) {
						return 61
					}
					if tzpolygon.Poly[470].Contains(lat, lng) {
						return 64
					}
					if tzpolygon.Poly[471].Contains(lat, lng) {
						return 64
					}
					if tzpolygon.Poly[472].Contains(lat, lng) {
						return 66
					} else {
						return 68
					}
				} else {
					if tzpolygon.Poly[473].Contains(lat, lng) {
						return 61
					}
					if tzpolygon.Poly[474].Contains(lat, lng) {
						return 63
					}
					if tzpolygon.Poly[475].Contains(lat, lng) {
						return 67
					} else {
						return 68
					}
				}
			} else if lng < -66.746146 {
				if tzpolygon.Poly[476].Contains(lat, lng) {
					return 67
				} else {
					return 63
				}
			} else {
				if tzpolygon.Poly[477].Contains(lat, lng) {
					return 61
				}
				if tzpolygon.Poly[478].Contains(lat, lng) {
					return 61
				}
				if tzpolygon.Poly[479].Contains(lat, lng) {
					return 63
				} else {
					return 60
				}
			}
		} else {
			if tzpolygon.Poly[480].Contains(lat, lng) {
				return 59
			}
			if tzpolygon.Poly[481].Contains(lat, lng) {
				return 61
			} else {
				return 66
			}
		}
	} else if lat < -30.085396 {
		if lat < -33.261612 {
			if lng < -60.260223 {
				if tzpolygon.Poly[482].Contains(lat, lng) {
					return 61
				} else {
					return 59
				}
			} else if lng < -55.703699 {
				if tzpolygon.Poly[483].Contains(lat, lng) {
					return 61
				}
				if tzpolygon.Poly[484].Contains(lat, lng) {
					return 150
				} else {
					return 59
				}
			} else {
				if tzpolygon.Poly[485].Contains(lat, lng) {
					return 179
				} else {
					return 150
				}
			}
		} else if lng < -58.087644 {
			if tzpolygon.Poly[486].Contains(lat, lng) {
				return 61
			} else {
				return 150
			}
		} else if lng < -54.005825 {
			if lng < -56.046735 {
				if lat < -31.673504 {
					if tzpolygon.Poly[487].Contains(lat, lng) {
						return 61
					}
					if tzpolygon.Poly[488].Contains(lat, lng) {
						return 61
					} else {
						return 150
					}
				} else if lng < -57.067189 {
					if tzpolygon.Poly[489].Contains(lat, lng) {
						return 61
					}
					if tzpolygon.Poly[490].Contains(lat, lng) {
						return 179
					} else {
						return 150
					}
				} else {
					if tzpolygon.Poly[491].Contains(lat, lng) {
						return 150
					} else {
						return 179
					}
				}
			} else {
				if tzpolygon.Poly[492].Contains(lat, lng) {
					return 150
				} else {
					return 179
				}
			}
		} else {
			if tzpolygon.Poly[493].Contains(lat, lng) {
				return 150
			} else {
				return 179
			}
		}
	} else if lng < -55.883574 {
		if lat < -28.479231 {
			if tzpolygon.Poly[494].Contains(lat, lng) {
				return 179
			} else {
				return 61
			}
		} else {
			if tzpolygon.Poly[495].Contains(lat, lng) {
				return 179
			} else {
				return 61
			}
		}
	} else {
		if tzpolygon.Poly[496].Contains(lat, lng) {
			return 61
		} else {
			return 179
		}
	}
}
