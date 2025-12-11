package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call7(lat, lng float64) int {
	if lat < -24.971517 {
		if lng < -57.554695 {
			if lat < -27.256324 {
				if tzpolygon.Poly[497].Contains(lat, lng) {
					return 71
				} else {
					return 61
				}
			} else if lat < -25.443098 {
				if tzpolygon.Poly[498].Contains(lat, lng) {
					return 61
				} else {
					return 71
				}
			} else {
				if tzpolygon.Poly[499].Contains(lat, lng) {
					return 71
				} else {
					return 61
				}
			}
		} else if lng < -55.859440 {
			if tzpolygon.Poly[500].Contains(lat, lng) {
				return 61
			} else {
				return 71
			}
		} else if lng < -51.466260 {
			if lng < -53.662850 {
				if lat < -26.177634 {
					if lng < -54.761145 {
						if tzpolygon.Poly[501].Contains(lat, lng) {
							return 61
						} else {
							return 71
						}
					} else if lat < -26.780692 {
						if tzpolygon.Poly[502].Contains(lat, lng) {
							return 61
						} else {
							return 179
						}
					} else {
						if tzpolygon.Poly[503].Contains(lat, lng) {
							return 71
						}
						if tzpolygon.Poly[504].Contains(lat, lng) {
							return 179
						}
						if tzpolygon.Poly[505].Contains(lat, lng) {
							return 179
						} else {
							return 61
						}
					}
				} else if lng < -54.761145 {
					return 71
				} else if lat < -25.574576 {
					if lng < -54.211998 {
						if tzpolygon.Poly[506].Contains(lat, lng) {
							return 71
						}
						if tzpolygon.Poly[507].Contains(lat, lng) {
							return 179
						}
						if tzpolygon.Poly[508].Contains(lat, lng) {
							return 179
						} else {
							return 61
						}
					} else {
						if tzpolygon.Poly[509].Contains(lat, lng) {
							return 179
						}
						if tzpolygon.Poly[510].Contains(lat, lng) {
							return 179
						}
						if tzpolygon.Poly[511].Contains(lat, lng) {
							return 179
						}
						if tzpolygon.Poly[512].Contains(lat, lng) {
							return 179
						} else {
							return 61
						}
					}
				} else {
					if tzpolygon.Poly[513].Contains(lat, lng) {
						return 61
					}
					if tzpolygon.Poly[514].Contains(lat, lng) {
						return 61
					}
					if tzpolygon.Poly[515].Contains(lat, lng) {
						return 61
					}
					if tzpolygon.Poly[516].Contains(lat, lng) {
						return 61
					}
					if tzpolygon.Poly[517].Contains(lat, lng) {
						return 61
					}
					if tzpolygon.Poly[518].Contains(lat, lng) {
						return 71
					} else {
						return 179
					}
				}
			} else {
				if tzpolygon.Poly[519].Contains(lat, lng) {
					return 61
				}
				if tzpolygon.Poly[520].Contains(lat, lng) {
					return 61
				} else {
					return 179
				}
			}
		} else {
			return 179
		}
	} else if lng < -50.805843 {
		if lat < -19.331948 {
			if lng < -54.488672 {
				if lat < -22.151733 {
					if lng < -56.330086 {
						if tzpolygon.Poly[521].Contains(lat, lng) {
							return 83
						}
						if tzpolygon.Poly[522].Contains(lat, lng) {
							return 83
						} else {
							return 71
						}
					} else if lat < -23.561625 {
						if tzpolygon.Poly[523].Contains(lat, lng) {
							return 83
						} else {
							return 71
						}
					} else {
						if tzpolygon.Poly[524].Contains(lat, lng) {
							return 71
						} else {
							return 83
						}
					}
				} else if lng < -56.330086 {
					if lat < -20.741840 {
						if lng < -57.250793 {
							if tzpolygon.Poly[525].Contains(lat, lng) {
								return 83
							} else {
								return 71
							}
						} else {
							if tzpolygon.Poly[526].Contains(lat, lng) {
								return 71
							} else {
								return 83
							}
						}
					} else {
						if tzpolygon.Poly[527].Contains(lat, lng) {
							return 71
						}
						if tzpolygon.Poly[528].Contains(lat, lng) {
							return 71
						}
						if tzpolygon.Poly[529].Contains(lat, lng) {
							return 132
						} else {
							return 83
						}
					}
				} else {
					return 83
				}
			} else if lat < -22.151733 {
				if tzpolygon.Poly[530].Contains(lat, lng) {
					return 71
				}
				if tzpolygon.Poly[531].Contains(lat, lng) {
					return 83
				} else {
					return 179
				}
			} else {
				if tzpolygon.Poly[532].Contains(lat, lng) {
					return 179
				} else {
					return 83
				}
			}
		} else if lng < -54.488672 {
			if lat < -16.512163 {
				if lng < -56.330086 {
					if lat < -17.922055 {
						if tzpolygon.Poly[533].Contains(lat, lng) {
							return 132
						} else {
							return 83
						}
					} else if lng < -57.250793 {
						if tzpolygon.Poly[534].Contains(lat, lng) {
							return 92
						}
						if tzpolygon.Poly[535].Contains(lat, lng) {
							return 132
						} else {
							return 83
						}
					} else {
						if tzpolygon.Poly[536].Contains(lat, lng) {
							return 92
						}
						if tzpolygon.Poly[537].Contains(lat, lng) {
							return 92
						} else {
							return 83
						}
					}
				} else if lat < -17.922055 {
					return 83
				} else if lng < -55.409379 {
					if tzpolygon.Poly[538].Contains(lat, lng) {
						return 92
					} else {
						return 83
					}
				} else {
					if tzpolygon.Poly[539].Contains(lat, lng) {
						return 92
					} else {
						return 83
					}
				}
			} else {
				return 92
			}
		} else if lat < -16.512163 {
			if lng < -52.647375 {
				if lat < -17.922055 {
					if tzpolygon.Poly[540].Contains(lat, lng) {
						return 92
					}
					if tzpolygon.Poly[541].Contains(lat, lng) {
						return 92
					}
					if tzpolygon.Poly[542].Contains(lat, lng) {
						return 179
					} else {
						return 83
					}
				} else if lng < -53.568023 {
					if tzpolygon.Poly[543].Contains(lat, lng) {
						return 92
					} else {
						return 83
					}
				} else {
					if tzpolygon.Poly[544].Contains(lat, lng) {
						return 179
					} else {
						return 92
					}
				}
			} else {
				if tzpolygon.Poly[545].Contains(lat, lng) {
					return 83
				}
				if tzpolygon.Poly[546].Contains(lat, lng) {
					return 92
				} else {
					return 179
				}
			}
		} else if lng < -52.647258 {
			if tzpolygon.Poly[547].Contains(lat, lng) {
				return 179
			} else {
				return 92
			}
		} else if lat < -15.102270 {
			if tzpolygon.Poly[548].Contains(lat, lng) {
				return 179
			} else {
				return 92
			}
		} else {
			if tzpolygon.Poly[549].Contains(lat, lng) {
				return 179
			} else {
				return 92
			}
		}
	} else if lng < -44.648778 {
		if lat < -19.331948 {
			return 179
		} else if lng < -47.727311 {
			return 179
		} else if lat < -16.512163 {
			return 179
		} else if lng < -46.188044 {
			if tzpolygon.Poly[550].Contains(lat, lng) {
				return 73
			} else {
				return 179
			}
		} else if lat < -15.102270 {
			if tzpolygon.Poly[551].Contains(lat, lng) {
				return 73
			} else {
				return 179
			}
		} else {
			if tzpolygon.Poly[552].Contains(lat, lng) {
				return 179
			}
			if tzpolygon.Poly[553].Contains(lat, lng) {
				return 179
			} else {
				return 73
			}
		}
	} else if lat < -18.741865 {
		return 179
	} else if lng < -41.570246 {
		if lat < -16.217122 {
			return 179
		} else if lng < -43.109512 {
			if tzpolygon.Poly[554].Contains(lat, lng) {
				return 179
			} else {
				return 73
			}
		} else {
			if tzpolygon.Poly[555].Contains(lat, lng) {
				return 179
			} else {
				return 73
			}
		}
	} else if lat < -16.217122 {
		if lng < -40.030979 {
			if tzpolygon.Poly[556].Contains(lat, lng) {
				return 73
			} else {
				return 179
			}
		} else {
			if tzpolygon.Poly[557].Contains(lat, lng) {
				return 179
			}
			if tzpolygon.Poly[558].Contains(lat, lng) {
				return 179
			} else {
				return 73
			}
		}
	} else {
		if tzpolygon.Poly[559].Contains(lat, lng) {
			return 179
		} else {
			return 73
		}
	}
}
