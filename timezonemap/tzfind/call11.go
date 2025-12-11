package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call11(lat, lng float64) int {
	if lng < -45.696978 {
		if lat < -4.509060 {
			if lat < -9.100719 {
				if lng < -48.633171 {
					if lat < -11.396548 {
						if lng < -50.101268 {
							if lat < -12.544463 {
								if lng < -50.835316 {
									return 92
								} else if lat < -13.118421 {
									if tzpolygon.Poly[729].Contains(lat, lng) {
										return 179
									} else {
										return 92
									}
								} else if lng < -50.468292 {
									if tzpolygon.Poly[730].Contains(lat, lng) {
										return 58
									}
									if tzpolygon.Poly[731].Contains(lat, lng) {
										return 179
									}
									if tzpolygon.Poly[732].Contains(lat, lng) {
										return 179
									}
									if tzpolygon.Poly[733].Contains(lat, lng) {
										return 179
									} else {
										return 92
									}
								} else {
									if tzpolygon.Poly[734].Contains(lat, lng) {
										return 58
									}
									if tzpolygon.Poly[735].Contains(lat, lng) {
										return 58
									}
									if tzpolygon.Poly[736].Contains(lat, lng) {
										return 58
									} else {
										return 179
									}
								}
							} else {
								if tzpolygon.Poly[737].Contains(lat, lng) {
									return 92
								}
								if tzpolygon.Poly[738].Contains(lat, lng) {
									return 179
								} else {
									return 58
								}
							}
						} else {
							if tzpolygon.Poly[739].Contains(lat, lng) {
								return 58
							} else {
								return 179
							}
						}
					} else {
						if tzpolygon.Poly[740].Contains(lat, lng) {
							return 76
						}
						if tzpolygon.Poly[741].Contains(lat, lng) {
							return 92
						} else {
							return 58
						}
					}
				} else if lat < -11.396548 {
					if lng < -47.165075 {
						if lat < -12.544463 {
							if lng < -47.899123 {
								if tzpolygon.Poly[742].Contains(lat, lng) {
									return 179
								} else {
									return 58
								}
							} else {
								if tzpolygon.Poly[743].Contains(lat, lng) {
									return 179
								} else {
									return 58
								}
							}
						} else {
							return 58
						}
					} else if lat < -12.544463 {
						if lng < -46.431026 {
							if tzpolygon.Poly[744].Contains(lat, lng) {
								return 179
							} else {
								return 58
							}
						} else {
							if tzpolygon.Poly[745].Contains(lat, lng) {
								return 58
							}
							if tzpolygon.Poly[746].Contains(lat, lng) {
								return 179
							} else {
								return 73
							}
						}
					} else {
						if tzpolygon.Poly[747].Contains(lat, lng) {
							return 73
						} else {
							return 58
						}
					}
				} else if lng < -47.165075 {
					return 58
				} else if lat < -10.248634 {
					if tzpolygon.Poly[748].Contains(lat, lng) {
						return 73
					}
					if tzpolygon.Poly[749].Contains(lat, lng) {
						return 104
					}
					if tzpolygon.Poly[750].Contains(lat, lng) {
						return 104
					} else {
						return 58
					}
				} else if lng < -46.431026 {
					if tzpolygon.Poly[751].Contains(lat, lng) {
						return 104
					} else {
						return 58
					}
				} else {
					if tzpolygon.Poly[752].Contains(lat, lng) {
						return 73
					}
					if tzpolygon.Poly[753].Contains(lat, lng) {
						return 104
					} else {
						return 58
					}
				}
			} else if lng < -48.633171 {
				if tzpolygon.Poly[754].Contains(lat, lng) {
					return 58
				}
				if tzpolygon.Poly[755].Contains(lat, lng) {
					return 58
				}
				if tzpolygon.Poly[756].Contains(lat, lng) {
					return 104
				} else {
					return 76
				}
			} else if lat < -6.804889 {
				if lng < -47.165075 {
					if tzpolygon.Poly[757].Contains(lat, lng) {
						return 104
					} else {
						return 58
					}
				} else {
					if tzpolygon.Poly[758].Contains(lat, lng) {
						return 58
					} else {
						return 104
					}
				}
			} else if lng < -47.165075 {
				if lat < -5.656975 {
					if tzpolygon.Poly[759].Contains(lat, lng) {
						return 76
					}
					if tzpolygon.Poly[760].Contains(lat, lng) {
						return 104
					} else {
						return 58
					}
				} else {
					if tzpolygon.Poly[761].Contains(lat, lng) {
						return 58
					}
					if tzpolygon.Poly[762].Contains(lat, lng) {
						return 76
					}
					if tzpolygon.Poly[763].Contains(lat, lng) {
						return 76
					} else {
						return 104
					}
				}
			} else {
				return 104
			}
		} else if lat < 0.082599 {
			if lng < -48.633171 {
				return 76
			} else if lat < -2.213230 {
				if lng < -47.165075 {
					if tzpolygon.Poly[764].Contains(lat, lng) {
						return 104
					} else {
						return 76
					}
				} else if lat < -3.361145 {
					if tzpolygon.Poly[765].Contains(lat, lng) {
						return 76
					} else {
						return 104
					}
				} else if lng < -46.431026 {
					if tzpolygon.Poly[766].Contains(lat, lng) {
						return 104
					}
					if tzpolygon.Poly[767].Contains(lat, lng) {
						return 104
					}
					if tzpolygon.Poly[768].Contains(lat, lng) {
						return 104
					} else {
						return 76
					}
				} else {
					if tzpolygon.Poly[769].Contains(lat, lng) {
						return 76
					}
					if tzpolygon.Poly[770].Contains(lat, lng) {
						return 76
					}
					if tzpolygon.Poly[771].Contains(lat, lng) {
						return 76
					}
					if tzpolygon.Poly[772].Contains(lat, lng) {
						return 76
					} else {
						return 104
					}
				}
			} else {
				if tzpolygon.Poly[773].Contains(lat, lng) {
					return 104
				} else {
					return 76
				}
			}
		} else {
			return 76
		}
	} else if lat < -7.262677 {
		if lng < -40.162602 {
			if lat < -10.477527 {
				if tzpolygon.Poly[774].Contains(lat, lng) {
					return 104
				} else {
					return 73
				}
			} else if lng < -42.929790 {
				if tzpolygon.Poly[775].Contains(lat, lng) {
					return 104
				} else {
					return 73
				}
			} else if lat < -8.870102 {
				if lng < -41.546196 {
					if tzpolygon.Poly[776].Contains(lat, lng) {
						return 73
					} else {
						return 104
					}
				} else {
					if tzpolygon.Poly[777].Contains(lat, lng) {
						return 104
					}
					if tzpolygon.Poly[778].Contains(lat, lng) {
						return 172
					} else {
						return 73
					}
				}
			} else if lng < -41.546196 {
				return 104
			} else if lat < -8.066389 {
				if tzpolygon.Poly[779].Contains(lat, lng) {
					return 73
				}
				if tzpolygon.Poly[780].Contains(lat, lng) {
					return 104
				} else {
					return 172
				}
			} else {
				if tzpolygon.Poly[781].Contains(lat, lng) {
					return 172
				} else {
					return 104
				}
			}
		} else if lat < -10.477527 {
			if lng < -38.150959 {
				if tzpolygon.Poly[782].Contains(lat, lng) {
					return 136
				} else {
					return 73
				}
			} else {
				if tzpolygon.Poly[783].Contains(lat, lng) {
					return 73
				}
				if tzpolygon.Poly[784].Contains(lat, lng) {
					return 73
				} else {
					return 136
				}
			}
		} else if lng < -37.395413 {
			if lat < -8.870102 {
				if lng < -38.779007 {
					if tzpolygon.Poly[785].Contains(lat, lng) {
						return 172
					} else {
						return 73
					}
				} else if lat < -9.673815 {
					if tzpolygon.Poly[786].Contains(lat, lng) {
						return 136
					} else {
						return 73
					}
				} else if lng < -38.087210 {
					if tzpolygon.Poly[787].Contains(lat, lng) {
						return 136
					}
					if tzpolygon.Poly[788].Contains(lat, lng) {
						return 172
					}
					if tzpolygon.Poly[789].Contains(lat, lng) {
						return 172
					} else {
						return 73
					}
				} else {
					if tzpolygon.Poly[790].Contains(lat, lng) {
						return 73
					}
					if tzpolygon.Poly[791].Contains(lat, lng) {
						return 172
					}
					if tzpolygon.Poly[792].Contains(lat, lng) {
						return 172
					} else {
						return 136
					}
				}
			} else if lng < -38.779007 {
				if lat < -8.066389 {
					if tzpolygon.Poly[793].Contains(lat, lng) {
						return 73
					} else {
						return 172
					}
				} else {
					if tzpolygon.Poly[794].Contains(lat, lng) {
						return 172
					} else {
						return 104
					}
				}
			} else {
				if tzpolygon.Poly[795].Contains(lat, lng) {
					return 73
				}
				if tzpolygon.Poly[796].Contains(lat, lng) {
					return 73
				}
				if tzpolygon.Poly[797].Contains(lat, lng) {
					return 104
				}
				if tzpolygon.Poly[798].Contains(lat, lng) {
					return 136
				} else {
					return 172
				}
			}
		} else if lat < -8.870102 {
			if tzpolygon.Poly[799].Contains(lat, lng) {
				return 172
			}
			if tzpolygon.Poly[800].Contains(lat, lng) {
				return 172
			}
			if tzpolygon.Poly[801].Contains(lat, lng) {
				return 172
			}
			if tzpolygon.Poly[802].Contains(lat, lng) {
				return 172
			} else {
				return 136
			}
		} else if lng < -36.011819 {
			if lat < -8.066389 {
				if tzpolygon.Poly[803].Contains(lat, lng) {
					return 104
				} else {
					return 172
				}
			} else {
				if tzpolygon.Poly[804].Contains(lat, lng) {
					return 172
				}
				if tzpolygon.Poly[805].Contains(lat, lng) {
					return 172
				} else {
					return 104
				}
			}
		} else {
			if tzpolygon.Poly[806].Contains(lat, lng) {
				return 104
			}
			if tzpolygon.Poly[807].Contains(lat, lng) {
				return 136
			}
			if tzpolygon.Poly[808].Contains(lat, lng) {
				return 136
			}
			if tzpolygon.Poly[809].Contains(lat, lng) {
				return 136
			} else {
				return 172
			}
		}
	} else {
		return 104
	}
}
