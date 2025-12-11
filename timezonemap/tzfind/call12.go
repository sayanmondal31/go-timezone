package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call12(lat, lng float64) int {
	if lat < 8.603884 {
		if lng < -51.569364 {
			if lng < -66.619944 {
				return call10(lat, lng)
			} else if lat < -7.348293 {
				if lng < -58.136618 {
					if lng < -62.378281 {
						if lat < -10.520335 {
							if lng < -64.499112 {
								if lat < -12.106357 {
									if tzpolygon.Poly[810].Contains(lat, lng) {
										return 167
									}
									if tzpolygon.Poly[811].Contains(lat, lng) {
										return 167
									}
									if tzpolygon.Poly[812].Contains(lat, lng) {
										return 167
									} else {
										return 132
									}
								} else {
									if tzpolygon.Poly[813].Contains(lat, lng) {
										return 167
									} else {
										return 132
									}
								}
							} else if lat < -12.106357 {
								if lng < -63.438697 {
									if tzpolygon.Poly[814].Contains(lat, lng) {
										return 167
									}
									if tzpolygon.Poly[815].Contains(lat, lng) {
										return 167
									} else {
										return 132
									}
								} else {
									if tzpolygon.Poly[816].Contains(lat, lng) {
										return 167
									} else {
										return 132
									}
								}
							} else {
								return 167
							}
						} else if lng < -64.499112 {
							if lat < -8.934314 {
								if lng < -65.559528 {
									if lat < -9.727325 {
										if tzpolygon.Poly[817].Contains(lat, lng) {
											return 167
										} else {
											return 132
										}
									} else {
										if tzpolygon.Poly[818].Contains(lat, lng) {
											return 167
										} else {
											return 138
										}
									}
								} else {
									if tzpolygon.Poly[819].Contains(lat, lng) {
										return 132
									}
									if tzpolygon.Poly[820].Contains(lat, lng) {
										return 138
									} else {
										return 167
									}
								}
							} else {
								return 138
							}
						} else {
							if tzpolygon.Poly[821].Contains(lat, lng) {
								return 167
							} else {
								return 138
							}
						}
					} else if lat < -10.520335 {
						if lng < -60.257449 {
							if lat < -12.106357 {
								if lng < -61.317865 {
									if tzpolygon.Poly[822].Contains(lat, lng) {
										return 167
									} else {
										return 132
									}
								} else {
									if tzpolygon.Poly[823].Contains(lat, lng) {
										return 92
									}
									if tzpolygon.Poly[824].Contains(lat, lng) {
										return 132
									} else {
										return 167
									}
								}
							} else {
								if tzpolygon.Poly[825].Contains(lat, lng) {
									return 92
								} else {
									return 167
								}
							}
						} else {
							if tzpolygon.Poly[826].Contains(lat, lng) {
								return 167
							} else {
								return 92
							}
						}
					} else if lng < -60.257449 {
						if lat < -8.934314 {
							if tzpolygon.Poly[827].Contains(lat, lng) {
								return 167
							} else {
								return 92
							}
						} else {
							if tzpolygon.Poly[828].Contains(lat, lng) {
								return 92
							}
							if tzpolygon.Poly[829].Contains(lat, lng) {
								return 138
							} else {
								return 167
							}
						}
					} else {
						if tzpolygon.Poly[830].Contains(lat, lng) {
							return 138
						} else {
							return 92
						}
					}
				} else if lng < -54.852991 {
					if tzpolygon.Poly[831].Contains(lat, lng) {
						return 176
					} else {
						return 92
					}
				} else {
					if tzpolygon.Poly[832].Contains(lat, lng) {
						return 92
					}
					if tzpolygon.Poly[833].Contains(lat, lng) {
						return 176
					} else {
						return 76
					}
				}
			} else if lng < -56.097000 {
				return call9(lat, lng)
			} else if lat < -0.579146 {
				if lat < -3.963720 {
					if lng < -53.833182 {
						return 176
					} else if lat < -5.656006 {
						if tzpolygon.Poly[834].Contains(lat, lng) {
							return 176
						} else {
							return 76
						}
					} else {
						if tzpolygon.Poly[835].Contains(lat, lng) {
							return 176
						} else {
							return 76
						}
					}
				} else if lng < -53.833182 {
					return 176
				} else if lat < -2.271433 {
					if tzpolygon.Poly[836].Contains(lat, lng) {
						return 176
					} else {
						return 76
					}
				} else {
					if tzpolygon.Poly[837].Contains(lat, lng) {
						return 176
					} else {
						return 76
					}
				}
			} else if lat < 2.805427 {
				if lng < -53.833182 {
					if lat < 1.113140 {
						return 176
					} else if lng < -54.965091 {
						if tzpolygon.Poly[838].Contains(lat, lng) {
							return 176
						} else {
							return 163
						}
					} else if lat < 1.959283 {
						if tzpolygon.Poly[839].Contains(lat, lng) {
							return 76
						} else {
							return 176
						}
					} else if lng < -54.399136 {
						if tzpolygon.Poly[840].Contains(lat, lng) {
							return 86
						}
						if tzpolygon.Poly[841].Contains(lat, lng) {
							return 163
						}
						if tzpolygon.Poly[842].Contains(lat, lng) {
							return 176
						} else {
							return 76
						}
					} else {
						if tzpolygon.Poly[843].Contains(lat, lng) {
							return 76
						}
						if tzpolygon.Poly[844].Contains(lat, lng) {
							return 163
						} else {
							return 86
						}
					}
				} else if lat < 1.113140 {
					if tzpolygon.Poly[845].Contains(lat, lng) {
						return 176
					}
					if tzpolygon.Poly[846].Contains(lat, lng) {
						return 176
					} else {
						return 76
					}
				} else if lng < -52.701273 {
					if tzpolygon.Poly[847].Contains(lat, lng) {
						return 86
					}
					if tzpolygon.Poly[848].Contains(lat, lng) {
						return 176
					} else {
						return 76
					}
				} else {
					if tzpolygon.Poly[849].Contains(lat, lng) {
						return 86
					} else {
						return 76
					}
				}
			} else if lng < -53.833182 {
				if lat < 4.497713 {
					if tzpolygon.Poly[850].Contains(lat, lng) {
						return 163
					} else {
						return 86
					}
				} else {
					if tzpolygon.Poly[851].Contains(lat, lng) {
						return 86
					} else {
						return 163
					}
				}
			} else {
				if tzpolygon.Poly[852].Contains(lat, lng) {
					return 76
				} else {
					return 86
				}
			}
		} else {
			return call11(lat, lng)
		}
	} else if lng < -67.990797 {
		if lng < -69.661226 {
			if lng < -70.927056 {
				if lat < 11.961238 {
					if lng < -72.858752 {
						if tzpolygon.Poly[853].Contains(lat, lng) {
							return 85
						} else {
							return 80
						}
					} else {
						if tzpolygon.Poly[854].Contains(lat, lng) {
							return 85
						} else {
							return 80
						}
					}
				} else {
					if tzpolygon.Poly[855].Contains(lat, lng) {
						return 85
					} else {
						return 80
					}
				}
			} else {
				if tzpolygon.Poly[856].Contains(lat, lng) {
					return 85
				} else {
					return 57
				}
			}
		} else {
			if tzpolygon.Poly[857].Contains(lat, lng) {
				return 85
			}
			if tzpolygon.Poly[858].Contains(lat, lng) {
				return 93
			} else {
				return 131
			}
		}
	} else if lat < 12.324735 {
		if lat < 11.562837 {
			if tzpolygon.Poly[859].Contains(lat, lng) {
				return 85
			} else {
				return 166
			}
		} else if lng < -62.404854 {
			return 85
		} else {
			return 109
		}
	} else if lng < -60.791134 {
		if lng < -61.173214 {
			if tzpolygon.Poly[860].Contains(lat, lng) {
				return 109
			} else {
				return 187
			}
		} else {
			if tzpolygon.Poly[861].Contains(lat, lng) {
				return 185
			} else {
				return 187
			}
		}
	} else {
		return 75
	}
}
