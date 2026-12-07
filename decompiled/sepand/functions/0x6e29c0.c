// rea decompile_all
// name: main.(*NativeServer).snapshot
// address: 0x6e29c0
// body: available
// range: 0x6e29c0-0x6e328e inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Variable defined which should be unmapped: m */

void main___NativeServer__snapshot(main_NativeServer *n,map_string_interface___ ~r0)

{
  undefined8 uVar1;
  time_Time ~r0_00;
  error ~r1;
  __uint8 ~r0_01;
  __string ~r0_02;
  error ~r1_00;
  internal_runtime_maps_Map *m_00;
  undefined8 *extraout_RAX;
  undefined8 *extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  undefined8 *extraout_RAX_02;
  undefined8 *extraout_RAX_03;
  undefined8 *extraout_RAX_04;
  undefined8 extraout_RAX_05;
  undefined8 *extraout_RAX_06;
  undefined8 *extraout_RAX_07;
  undefined8 extraout_RAX_08;
  undefined8 *extraout_RAX_09;
  undefined8 *extraout_RAX_10;
  undefined8 extraout_RAX_11;
  undefined8 *extraout_RAX_12;
  undefined8 *extraout_RAX_13;
  uint extraout_RAX_14;
  undefined8 extraout_RAX_15;
  undefined8 *extraout_RAX_16;
  undefined8 *extraout_RAX_17;
  undefined8 extraout_RAX_18;
  undefined8 *extraout_RAX_19;
  undefined8 *extraout_RAX_20;
  undefined8 *extraout_RAX_21;
  undefined8 *extraout_RAX_22;
  undefined8 extraout_RAX_23;
  undefined8 *extraout_RAX_24;
  undefined8 *extraout_RAX_25;
  undefined8 extraout_RAX_26;
  undefined8 *extraout_RAX_27;
  undefined8 *extraout_RAX_28;
  undefined8 extraout_RAX_29;
  undefined8 *extraout_RAX_30;
  undefined8 *extraout_RAX_31;
  undefined8 extraout_RAX_32;
  undefined8 *extraout_RAX_33;
  undefined8 *extraout_RAX_34;
  undefined8 extraout_RAX_35;
  undefined8 *extraout_RAX_36;
  undefined8 *extraout_RAX_37;
  undefined8 extraout_RAX_38;
  undefined8 *extraout_RAX_39;
  undefined8 *extraout_RAX_40;
  uint64 val;
  undefined8 extraout_RAX_41;
  undefined8 *extraout_RAX_42;
  undefined8 *extraout_RAX_43;
  uint8 *ptr;
  int extraout_RAX_44;
  int ~r0_03;
  int extraout_RAX_45;
  undefined8 extraout_RAX_46;
  undefined8 *extraout_RAX_47;
  undefined8 *extraout_RAX_48;
  undefined8 *puVar2;
  sdword sVar3;
  undefined8 extraout_RCX;
  undefined8 extraout_RCX_00;
  undefined8 extraout_RCX_01;
  undefined8 extraout_RCX_02;
  undefined8 extraout_RCX_03;
  undefined8 extraout_RCX_04;
  undefined8 extraout_RCX_05;
  undefined8 extraout_RCX_06;
  undefined8 extraout_RCX_07;
  int iVar4;
  undefined8 extraout_RCX_08;
  undefined8 extraout_RCX_09;
  undefined8 extraout_RCX_10;
  undefined8 extraout_RCX_11;
  void *extraout_RBX;
  void *extraout_RBX_00;
  void *extraout_RBX_01;
  void *extraout_RBX_02;
  void *extraout_RBX_03;
  void *extraout_RBX_04;
  void *extraout_RBX_05;
  void *extraout_RBX_06;
  void *extraout_RBX_07;
  void *extraout_RBX_08;
  void *extraout_RBX_09;
  void *extraout_RBX_10;
  void *extraout_RBX_11;
  void *extraout_RBX_12;
  void *extraout_RBX_13;
  void *pvVar5;
  void *x;
  int extraout_RBX_14;
  int extraout_RBX_15;
  void *x_00;
  int n_00;
  int extraout_RBX_16;
  int extraout_RBX_17;
  void *x_01;
  runtime_MemStats *prVar6;
  int extraout_RDI;
  undefined8 *extraout_R11;
  undefined8 *extraout_R11_00;
  undefined8 *extraout_R11_01;
  undefined8 *extraout_R11_02;
  undefined8 *extraout_R11_03;
  undefined8 *extraout_R11_04;
  undefined8 *extraout_R11_05;
  undefined8 *extraout_R11_06;
  undefined8 *extraout_R11_07;
  undefined8 *extraout_R11_08;
  undefined8 *extraout_R11_09;
  undefined8 *extraout_R11_10;
  undefined8 *extraout_R11_11;
  undefined8 *extraout_R11_12;
  undefined8 *extraout_R11_13;
  undefined8 *extraout_R11_14;
  undefined8 *extraout_R11_15;
  int unaff_R14;
  bool bVar7;
  byte bVar8;
  undefined1 uStack0000000000000000;
  main_NativeServer *pmStack0000000000000008;
  string in_stack_ffffffffffffe928;
  time_Location *in_stack_ffffffffffffe938;
  void *in_stack_ffffffffffffe940;
  undefined4 in_stack_ffffffffffffe948;
  uint32 uVar9;
  internal_abi_ITab *local_16b0;
  runtime_MemStats m;
  
                    /* Unresolved local var: map[string]interface_{} s@[???] */
  bVar8 = 0;
  pmStack0000000000000008 = n;
  while ((&uStack0000000000000000 < (undefined1 *)0x1658 ||
         (&m.HeapReleased <= *(undefined1 **)(unaff_R14 + 0x10)))) {
    runtime_morestack_noctxt();
  }
  m_00 = (internal_runtime_maps_Map *)
         (*(code *)(pmStack0000000000000008->router).tab[2].Inter)
                   ((pmStack0000000000000008->router).data);
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,m_00,in_stack_ffffffffffffe928,
             "rolemodeJuneJuly as hour in /etctrueuintmap[icmpigmp \r\t\nftpshttppop3smtp) = dialreadfile on bindunixHost&lt;&gt;POSTHEAD1080Etag%x\r\nDateGone/tmpopenstatsynclinkheapquitallgallprootitabsbrkdead is LEAFbase at Has used of  <==GOGC] = s + ,r2= pc=: p=cas1cas2cas3cas4cas5cas6\n\tm= sp= sp: lr: fp= gp= mp=bad\n) m=boolAtoiint8chanfunccallElemCtrlkind != ermsfsrmsse3avx2bmi1bmi23125bitsNameTypeFromDATAPINGIdleOpen0x%xhostconndateX4_2xn--sha1AVX2nulljson_-.*etagfromvaryasn1,#=:cx16sse2tcp5:checkflowsbulk_writeflushbulk0bulk1<nil>MarchAprilmonthLocalfalsevaluefloat  -%sErrorlinuxfileshttpsimap2imap3imapspop3shostsclose&amp;&#34;&#39;RangeHTTP1HTTP2HTTP3%s %qAllowFoundchmodlstatcount (at defersweeptestRtestWexecWhchanexecRschedsudogtimergscanmheaptracepanicsleepslicegcing MB,  got= ...\n objs max=scav  ptr ] = (trap:init  ms, fault and  tab= tag= top=[...], fp:tls: SSLv3Early via arrayGreekint16int32int64uint8Slotssse41sse42ssse31562578125ClassparseRealmutf-8%s*%d:pathSHA-1P-224P-256P-384P-521ECDSA%s@%s, \n\r\tBUG:  from into with,\\\'\"`rangebad nconfigtun-fd%d:%d;SundayMondayFridayAugustminutesecondtime: GOROOTstring\n    \tStringFormat[]bytenetdnsdomaingophertelnetlisten.onionip+netsocketspliceacceptunusedactiveclosedCookiePragmaExpect</a>.\nLockedreadatTMPDIRrenameremovehangupkilledallow"
            );
  *extraout_RAX = &DAT_00a8a718;
  puVar2 = extraout_RAX;
  if (runtime_writeBarrier._0_4_ != 0) {
    uVar1 = extraout_RAX[1];
    runtime_gcWriteBarrier1();
    *extraout_R11 = uVar1;
    puVar2 = extraout_RAX_00;
  }
  puVar2[1] = &PTR_s_iranrolemodeJuneJuly_as_hour_in___0075b1fd_0x20_0077e9d0;
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,m_00,in_stack_ffffffffffffe928,
             "modeJuneJuly as hour in /etctrueuintmap[icmpigmp \r\t\nftpshttppop3smtp) = dialreadfile on bindunixHost&lt;&gt;POSTHEAD1080Etag%x\r\nDateGone/tmpopenstatsynclinkheapquitallgallprootitabsbrkdead is LEAFbase at Has used of  <==GOGC] = s + ,r2= pc=: p=cas1cas2cas3cas4cas5cas6\n\tm= sp= sp: lr: fp= gp= mp=bad\n) m=boolAtoiint8chanfunccallElemCtrlkind != ermsfsrmsse3avx2bmi1bmi23125bitsNameTypeFromDATAPINGIdleOpen0x%xhostconndateX4_2xn--sha1AVX2nulljson_-.*etagfromvaryasn1,#=:cx16sse2tcp5:checkflowsbulk_writeflushbulk0bulk1<nil>MarchAprilmonthLocalfalsevaluefloat  -%sErrorlinuxfileshttpsimap2imap3imapspop3shostsclose&amp;&#34;&#39;RangeHTTP1HTTP2HTTP3%s %qAllowFoundchmodlstatcount (at defersweeptestRtestWexecWhchanexecRschedsudogtimergscanmheaptracepanicsleepslicegcing MB,  got= ...\n objs max=scav  ptr ] = (trap:init  ms, fault and  tab= tag= top=[...], fp:tls: SSLv3Early via arrayGreekint16int32int64uint8Slotssse41sse42ssse31562578125ClassparseRealmutf-8%s*%d:pathSHA-1P-224P-256P-384P-521ECDSA%s@%s, \n\r\tBUG:  from into with,\\\'\"`rangebad nconfigtun-fd%d:%d;SundayMondayFridayAugustminutesecondtime: GOROOTstring\n    \tStringFormat[]bytenetdnsdomaingophertelnetlisten.onionip+netsocketspliceacceptunusedactiveclosedCookiePragmaExpect</a>.\nLockedreadatTMPDIRrenameremovehangupkilledallow"
            );
  *extraout_RAX_01 = &DAT_00a8a718;
  puVar2 = extraout_RAX_01;
  if (runtime_writeBarrier._0_4_ != 0) {
    uVar1 = extraout_RAX_01[1];
    runtime_gcWriteBarrier1();
    *extraout_R11_00 = uVar1;
    puVar2 = extraout_RAX_02;
  }
  puVar2[1] = &PTR_DAT_0077e9e0;
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,m_00,in_stack_ffffffffffffe928,
             "native_gointerfacerate_mbpsrss_bytesBigEndianWednesdaySeptemberlocaltimefiles,dnsdns,filesipv6-icmpattempts:net/http.HTTP/1.1 HTTP/1.0 <a href=\"See OtherUse ProxyForbiddenNot FoundToo Earlycontinuedinterruptbus errortimerSendpollCachetypelinksprofBlockstackpoolhchanLeafwbufSpansxRegAllocspanSPMCsGC (idle)mSpanDeadinittracescavtracepanicwaitchan sendpreemptedcoroutinesignal 32signal 33signal 34signal 35signal 36signal 37signal 38signal 39signal 40signal 41signal 42signal 43signal 44signal 45signal 46signal 47signal 48signal 49signal 50signal 51signal 52signal 53signal 54signal 55signal 56signal 57signal 58signal 59signal 60signal 61signal 62signal 63signal 64copystackLINUX_2.6finalizer ms cpu,  (forced) wbuf1.n= wbuf2.n= s.limit= s.state= B work ( B exp.)  marked   unmarked in use)\n, size = bad prune, tail = newosprocrecover:  not in [ , goid= ctxt != 0, oldval=, newval= threads=: status= blocked= lockedg=atomicor8 runtime= sigcode= m->curg=(unknown)total < 0traceback (leaked)(durable)} stack=[ gp.goid= lockedm=ML-DSA-44ML-DSA-65ML-DSA-87%s %x %x\nMLKEM1024config_idHandshakein number of type ParseBoolParseUintInheritedcomplex64invalid nreflect: funcargs(bad indirInterfacepclmulqdqrwxrwxrwx244140625ClassINETAuthorityquestions%s %q: %sempty urlimage/bmpimage/gifvideo/mp4image/pngvideo/avifont/woffforwarded[%v = %d]data_flowauthority/cpu.max"
            );
  *extraout_RAX_03 = &DAT_00a8ab18;
  puVar2 = extraout_RAX_03;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier1();
    *extraout_R11_01 = extraout_RCX;
    puVar2 = extraout_RAX_04;
  }
  puVar2[1] = 0x78d3c8;
  runtime_convTstring(in_stack_ffffffffffffe928,(pmStack0000000000000008->cfg).Tun.Name.str);
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,m_00,in_stack_ffffffffffffe928,
             "interfacerate_mbpsrss_bytesBigEndianWednesdaySeptemberlocaltimefiles,dnsdns,filesipv6-icmpattempts:net/http.HTTP/1.1 HTTP/1.0 <a href=\"See OtherUse ProxyForbiddenNot FoundToo Earlycontinuedinterruptbus errortimerSendpollCachetypelinksprofBlockstackpoolhchanLeafwbufSpansxRegAllocspanSPMCsGC (idle)mSpanDeadinittracescavtracepanicwaitchan sendpreemptedcoroutinesignal 32signal 33signal 34signal 35signal 36signal 37signal 38signal 39signal 40signal 41signal 42signal 43signal 44signal 45signal 46signal 47signal 48signal 49signal 50signal 51signal 52signal 53signal 54signal 55signal 56signal 57signal 58signal 59signal 60signal 61signal 62signal 63signal 64copystackLINUX_2.6finalizer ms cpu,  (forced) wbuf1.n= wbuf2.n= s.limit= s.state= B work ( B exp.)  marked   unmarked in use)\n, size = bad prune, tail = newosprocrecover:  not in [ , goid= ctxt != 0, oldval=, newval= threads=: status= blocked= lockedg=atomicor8 runtime= sigcode= m->curg=(unknown)total < 0traceback (leaked)(durable)} stack=[ gp.goid= lockedm=ML-DSA-44ML-DSA-65ML-DSA-87%s %x %x\nMLKEM1024config_idHandshakein number of type ParseBoolParseUintInheritedcomplex64invalid nreflect: funcargs(bad indirInterfacepclmulqdqrwxrwxrwx244140625ClassINETAuthorityquestions%s %q: %sempty urlimage/bmpimage/gifvideo/mp4image/pngvideo/avifont/woffforwarded[%v = %d]data_flowauthority/cpu.max"
            );
  *extraout_RAX_06 = &DAT_00a8a718;
  puVar2 = extraout_RAX_06;
  pvVar5 = extraout_RBX;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier2();
    *extraout_R11_02 = extraout_RAX_05;
    extraout_R11_02[1] = extraout_RCX_00;
    puVar2 = extraout_RAX_07;
    pvVar5 = extraout_RBX_00;
  }
  puVar2[1] = extraout_RAX_05;
  runtime_convT64((uint64)(pmStack0000000000000008->cfg).RateMbps,pvVar5);
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,m_00,in_stack_ffffffffffffe928,
             "rate_mbpsrss_bytesBigEndianWednesdaySeptemberlocaltimefiles,dnsdns,filesipv6-icmpattempts:net/http.HTTP/1.1 HTTP/1.0 <a href=\"See OtherUse ProxyForbiddenNot FoundToo Earlycontinuedinterruptbus errortimerSendpollCachetypelinksprofBlockstackpoolhchanLeafwbufSpansxRegAllocspanSPMCsGC (idle)mSpanDeadinittracescavtracepanicwaitchan sendpreemptedcoroutinesignal 32signal 33signal 34signal 35signal 36signal 37signal 38signal 39signal 40signal 41signal 42signal 43signal 44signal 45signal 46signal 47signal 48signal 49signal 50signal 51signal 52signal 53signal 54signal 55signal 56signal 57signal 58signal 59signal 60signal 61signal 62signal 63signal 64copystackLINUX_2.6finalizer ms cpu,  (forced) wbuf1.n= wbuf2.n= s.limit= s.state= B work ( B exp.)  marked   unmarked in use)\n, size = bad prune, tail = newosprocrecover:  not in [ , goid= ctxt != 0, oldval=, newval= threads=: status= blocked= lockedg=atomicor8 runtime= sigcode= m->curg=(unknown)total < 0traceback (leaked)(durable)} stack=[ gp.goid= lockedm=ML-DSA-44ML-DSA-65ML-DSA-87%s %x %x\nMLKEM1024config_idHandshakein number of type ParseBoolParseUintInheritedcomplex64invalid nreflect: funcargs(bad indirInterfacepclmulqdqrwxrwxrwx244140625ClassINETAuthorityquestions%s %q: %sempty urlimage/bmpimage/gifvideo/mp4image/pngvideo/avifont/woffforwarded[%v = %d]data_flowauthority/cpu.max"
            );
  *extraout_RAX_09 = &DAT_00a8aad8;
  puVar2 = extraout_RAX_09;
  pvVar5 = extraout_RBX_01;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier2();
    *extraout_R11_03 = extraout_RAX_08;
    extraout_R11_03[1] = extraout_RCX_01;
    puVar2 = extraout_RAX_10;
    pvVar5 = extraout_RBX_02;
  }
  puVar2[1] = extraout_RAX_08;
  runtime_convT64((uint64)(pmStack0000000000000008->cfg).Tun.ShapeMbps,pvVar5);
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,m_00,in_stack_ffffffffffffe928,&DAT_0075c76d);
  *extraout_RAX_12 = &DAT_00a8aad8;
  puVar2 = extraout_RAX_12;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier2();
    *extraout_R11_04 = extraout_RAX_11;
    extraout_R11_04[1] = extraout_RCX_02;
    puVar2 = extraout_RAX_13;
  }
  puVar2[1] = extraout_RAX_11;
  ~r0_00.loc = in_stack_ffffffffffffe938;
  ~r0_00.wall = (uint64)in_stack_ffffffffffffe928.str;
  ~r0_00.ext = in_stack_ffffffffffffe928.len;
  time_Now(~r0_00);
  pvVar5 = extraout_RBX_03;
  if ((int)extraout_RAX_14 < 0) {
    pvVar5 = (void *)(((extraout_RAX_14 & 0x7fffffffffffffff) >> 0x1e) + 0xdd7b17f80);
  }
  runtime_convT64((uint64)((double)((int)pvVar5 * 1000000000 +
                                    (int)(sdword)((dword)extraout_RAX_14 & 0x3fffffff) +
                                   -0x5e4dfc14c2e60000) / 1000000000.0),pvVar5);
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,m_00,in_stack_ffffffffffffe928,&DAT_0075c777);
  *extraout_RAX_16 = &DAT_00a8aad8;
  puVar2 = extraout_RAX_16;
  pvVar5 = extraout_RBX_04;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier2();
    *extraout_R11_05 = extraout_RAX_15;
    extraout_R11_05[1] = extraout_RCX_03;
    puVar2 = extraout_RAX_17;
    pvVar5 = extraout_RBX_05;
  }
  puVar2[1] = extraout_RAX_15;
  runtime_convT64((pmStack0000000000000008->reloads).v,pvVar5);
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,m_00,in_stack_ffffffffffffe928,&DAT_007602c1);
  *extraout_RAX_19 = &DAT_00a8a918;
  puVar2 = extraout_RAX_19;
  if (runtime_writeBarrier._0_4_ != 0) {
    uVar1 = extraout_RAX_19[1];
    runtime_gcWriteBarrier2();
    *extraout_R11_06 = extraout_RAX_18;
    extraout_R11_06[1] = uVar1;
    puVar2 = extraout_RAX_20;
  }
  puVar2[1] = extraout_RAX_18;
  uVar9 = (pmStack0000000000000008->reloadError).v;
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,m_00,in_stack_ffffffffffffe928,&DAT_00762d4a);
  *extraout_RAX_21 = &DAT_00a8ab18;
  bVar7 = uVar9 != 0;
  puVar2 = extraout_RAX_21;
  pvVar5 = extraout_RBX_06;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier1();
    *extraout_R11_07 = extraout_RCX_04;
    puVar2 = extraout_RAX_22;
    pvVar5 = extraout_RBX_07;
  }
  puVar2[1] = runtime_staticuint64s + (uint)bVar7 * 8;
  runtime_convT64((pmStack0000000000000008->activeConnections).v,pvVar5);
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,m_00,in_stack_ffffffffffffe928,
             "active_connectionscannot be negativereflect.Value.Uint: day out of rangeTime.MarshalJSON: Time.MarshalText: unknown time zone value out of rangeflag %q contains =flag redefined: %sserver misbehavinginvalid IP address/etc/nsswitch.confinvalid criteria: Proxy-Authenticate404 page not foundconnection refusedTemporary RedirectPermanent RedirectMethod Not AllowedExpectation Failedbad Content-Lengthinput/output errorno child processesfile name too longno locks availableidentifier removedmultihop attemptedRFS specific errorstreams pipe erroroperation canceledsegmentation faultunable to parse IPnetip.ParsePrefix(context.Backgroundadaptivestackstartdontfreezetheworldtraceadvanceperiodtracebackancestorsgarbage collectionsync.RWMutex.RLockGC worker (active)stopping the worldwait until GC endssystem page size (  but memory size /gc/pauses:seconds because dotdotdotruntime: npages = invalid skip valueruntime: range = {runtime: released=index out of rangeruntime:   gp: gp=runtime: getg:  g=forEachP: not done in async preempt\ninstruction bytes:mp.gsignal stack [bad manualFreeListruntime: textAddr  frames elided...\n, locked to thread, synctest bubble bufio: buffer fullunexpected messageexport restrictionat start of stringafter object valuein numeric literalreflect.Value.Elemreflect.Value.Typereflect: Zero(nil)298023223876953125RCodeServerFailureuse of closed fileinvalid character invalid IP-literalapplication/x-gzipFLOW_CONTROL_ERRORframe_goaway_shortUNKNOWN_SETTING_%dconnection is idleunexpected type %Ttrailers_not_endedtrailers_too_large/cpu.cfs_quota_us"
            );
  *extraout_RAX_24 = &DAT_00a8a8d8;
  puVar2 = extraout_RAX_24;
  pvVar5 = extraout_RBX_08;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier2();
    *extraout_R11_08 = extraout_RAX_23;
    extraout_R11_08[1] = extraout_RCX_05;
    puVar2 = extraout_RAX_25;
    pvVar5 = extraout_RBX_09;
  }
  puVar2[1] = extraout_RAX_23;
  runtime_convT64((pmStack0000000000000008->requests).v,pvVar5);
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,m_00,in_stack_ffffffffffffe928,&DAT_0075bd93);
  *extraout_RAX_27 = &DAT_00a8a918;
  puVar2 = extraout_RAX_27;
  pvVar5 = extraout_RBX_10;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier2();
    *extraout_R11_09 = extraout_RAX_26;
    extraout_R11_09[1] = extraout_RCX_06;
    puVar2 = extraout_RAX_28;
    pvVar5 = extraout_RBX_11;
  }
  puVar2[1] = extraout_RAX_26;
  runtime_convT64((pmStack0000000000000008->rejected).v,pvVar5);
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,m_00,in_stack_ffffffffffffe928,&DAT_0075bd9b);
  *extraout_RAX_30 = &DAT_00a8a918;
  puVar2 = extraout_RAX_30;
  pvVar5 = extraout_RBX_12;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier2();
    *extraout_R11_10 = extraout_RAX_29;
    extraout_R11_10[1] = extraout_RCX_07;
    puVar2 = extraout_RAX_31;
    pvVar5 = extraout_RBX_13;
  }
  puVar2[1] = extraout_RAX_29;
  runtime_convT64((pmStack0000000000000008->attached).v,pvVar5);
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,m_00,in_stack_ffffffffffffe928,
             "attached_total: extra text: /etc/protocolsinternal errorunknown mode: invalid methodPRI * HTTP/2.0Not Acceptableno such deviceis a directorytext file busyfile too largetoo many linkslevel 3 haltedlevel 2 haltedprotocol errortoo many userswindow changedprefix length invalid Prefixunexpected EOF.WithDeadline(userArenaStateGC (dedicated)read mem statsupdatemaxprocsgcstoptheworldprofstackdepthtraceallocfreeGC assist waitfinalizer waitsync.Cond.WaitSIGABRT: aborts.allocCount= Value of type runtime: mmap(nil elem type! to finalizer  finalizers + GC worker initruntime: full=runtime: want=scan: class L MB; allocated allspans arrayscavenge indexno deferreturnbad restart PC, called from\n-thread limit\nstopm spinningruntime: p id  nmidlelocked= needspinning= schedticks=[ randinit twicestore64 failedsemaRoot queuebad allocCountbad span statestack overflow untyped args  out of range no module data in goroutine runtime: goid=bad record MACinvalid syntaxunsafe.Pointer on zero Valueunknown method1907348632812595367431640625RCodeNameErrorResourceHeaderunreachable:  Accept-CharsetDkim-SignaturePROTOCOL_ERRORINTERNAL_ERRORREFUSED_STREAMMAX_FRAME_SIZEfirst_settingsping_on_streamtrailers_boguscontent-lengthREQUEST_METHODmalformed filesyscall failedcrypto/fips140mime/multipartx509sha256skidasynctimerchanzero parameter/etc/ssl/certsMLKEM1024-P384surrogate pairunknown optionneed more dataaccept-charsetdata truncatedunknown dsbytelistener failedcollector_errorwritten_packetsflow_lane_dropsflow_queue_peak: cannot parse ,M3.2.0,M11.1.0missing addressunknown networkPartial ContentRequest TimeoutLength RequiredNot ImplementedGateway Timeoutunexpected typebad trailer keyAccept-Encodingnegative offsetnot a directorycopy_file_range/proc/self/mapsno such processadvertise errornetwork is downno medium foundkey has expiredbad system callcomputeMaxProcsupdateMaxProcsGallocmRInternalGC (fractional)write heap dumpasyncpreemptoffcheckfinalizerstracebacklabelsforce gc (idle)sync.Mutex.Lockruntime.Goschedmalloc deadlockruntime error: scan missed a gmisal..." /* TRUNCATED STRING LITERAL */
            );
  *extraout_RAX_33 = &DAT_00a8a918;
  puVar2 = extraout_RAX_33;
  if (runtime_writeBarrier._0_4_ != 0) {
    uVar1 = extraout_RAX_33[1];
    runtime_gcWriteBarrier2();
    *extraout_R11_11 = extraout_RAX_32;
    extraout_R11_11[1] = uVar1;
    puVar2 = extraout_RAX_34;
  }
  puVar2[1] = extraout_RAX_32;
  prVar6 = &m;
  for (iVar4 = 0x2d2; iVar4 != 0; iVar4 = iVar4 + -1) {
    prVar6->Alloc = 0;
    prVar6 = (runtime_MemStats *)((int)prVar6 + (uint)bVar8 * -0x10 + 8);
  }
  runtime_ReadMemStats(&m);
  runtime_convT64(m.HeapAlloc,x);
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,m_00,in_stack_ffffffffffffe928,
             "go_heap_bytesgo_goroutinesnot available/etc/zoneinfoparsing time  out of rangeunknown unit  is too largeUsage of %s:\n (default %q) (default %v)lame referral/etc/servicesAuthorizationCache-ControlLast-ModifiedContent-RangeAccept-RangesIf-None-MatchReset ContentLoop Detectedlevel 3 resetexchange fulltimer expiredsrmount errorpower failurewakeableSleepprofMemActiveprofMemFuturetraceStackTabexecRInternaltestRInternalGC sweep waitsynctest.WaitSIGQUIT: quitSIGKILL: killout of memory is nil, not value method heap metadata span.base()=bad flushGen created at: \n, not pointer != sweepgen  MB globals,  work.nproc=  nStackRoots= flushedWork double unlock s.spanclass=GC span queue MB) workers=min too large-byte block (runtime: val=runtime: seq= failed with timer_settimefatal error: runtime: gp=  idlethreads= syscalltick=load64 failedxadd64 failedxchg64 failedmp.g0 stack [nil stackbase}\n\tsched={pc:, gp->status= pluginpath= : unknown pc  called from runtime: pid=tlsmaxrsasizeaccess denieduser canceledPKCS1WithSHA1ECDSAWithSHA1cipher_suitesCLIENT_RANDOMmaster secretkey expansioninvalid base dalTLDpSugct?3814697265625unknown errorname too long in host nameWINDOW_UPDATESTREAM_CLOSEDCONNECT_ERROR[FrameHeader unknown timersend_too_muchpath too longcrypto/subtlegocacheverifyhtml/templateinstallgorootinvalid ASN.1SHA256-RSAPSSSHA384-RSAPSSSHA512-RSAPSSemail addresstrailing dataSSL_CERT_FILEbad IV lengthMLKEM768-P256shared_secretinvalid UTF-8MarshalJSONTogzip, deflateaccept-rangesauthorizationcache-controlcontent-rangeif-none-matchlast-modifiedempty integerunsupported: HMAC-SHA2-256#failfipscastHKDF-SHA2-256carrier_epochsadaptive_queueContent-Lengthattached_total: extra text: /etc/protocolsinternal errorunknown mode: invalid methodPRI * HTTP/2.0Not Acceptableno such deviceis a directorytext file busyfile too largetoo many linkslevel 3 haltedlevel 2 haltedprotocol errortoo many userswindow changedprefix length invalid Prefixunexpected EOF.WithDeadline(userArenaStateGC (dedicated)read mem statsupdatemaxprocsgcstoptheworldprofstackdepthtr..." /* TRUNCATED STRING LITERAL */
            );
  *extraout_RAX_36 = &DAT_00a8a918;
  puVar2 = extraout_RAX_36;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier2();
    *extraout_R11_12 = extraout_RAX_35;
    extraout_R11_12[1] = extraout_RCX_08;
    puVar2 = extraout_RAX_37;
  }
  puVar2[1] = extraout_RAX_35;
                    /* Unresolved local var: int32 n@[???]
                       Unresolved local var: runtime.p * pp@[???] */
  sVar3 = (((sdword)runtime_allglen - runtime_sched.gFree.stack.size) -
          runtime_sched.gFree.noStack.size) - runtime_sched.ngsys.value;
  for (iVar4 = 0; iVar4 < runtime_allp.len; iVar4 = iVar4 + 1) {
    sVar3 = sVar3 - (runtime_allp.array[iVar4]->gFree).size;
  }
  if (sVar3 < 1) {
    sVar3 = 1;
  }
  runtime_convT64((int)sVar3,(void *)runtime_allp.len);
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,m_00,in_stack_ffffffffffffe928,
             "go_goroutinesnot available/etc/zoneinfoparsing time  out of rangeunknown unit  is too largeUsage of %s:\n (default %q) (default %v)lame referral/etc/servicesAuthorizationCache-ControlLast-ModifiedContent-RangeAccept-RangesIf-None-MatchReset ContentLoop Detectedlevel 3 resetexchange fulltimer expiredsrmount errorpower failurewakeableSleepprofMemActiveprofMemFuturetraceStackTabexecRInternaltestRInternalGC sweep waitsynctest.WaitSIGQUIT: quitSIGKILL: killout of memory is nil, not value method heap metadata span.base()=bad flushGen created at: \n, not pointer != sweepgen  MB globals,  work.nproc=  nStackRoots= flushedWork double unlock s.spanclass=GC span queue MB) workers=min too large-byte block (runtime: val=runtime: seq= failed with timer_settimefatal error: runtime: gp=  idlethreads= syscalltick=load64 failedxadd64 failedxchg64 failedmp.g0 stack [nil stackbase}\n\tsched={pc:, gp->status= pluginpath= : unknown pc  called from runtime: pid=tlsmaxrsasizeaccess denieduser canceledPKCS1WithSHA1ECDSAWithSHA1cipher_suitesCLIENT_RANDOMmaster secretkey expansioninvalid base dalTLDpSugct?3814697265625unknown errorname too long in host nameWINDOW_UPDATESTREAM_CLOSEDCONNECT_ERROR[FrameHeader unknown timersend_too_muchpath too longcrypto/subtlegocacheverifyhtml/templateinstallgorootinvalid ASN.1SHA256-RSAPSSSHA384-RSAPSSSHA512-RSAPSSemail addresstrailing dataSSL_CERT_FILEbad IV lengthMLKEM768-P256shared_secretinvalid UTF-8MarshalJSONTogzip, deflateaccept-rangesauthorizationcache-controlcontent-rangeif-none-matchlast-modifiedempty integerunsupported: HMAC-SHA2-256#failfipscastHKDF-SHA2-256carrier_epochsadaptive_queueContent-Lengthattached_total: extra text: /etc/protocolsinternal errorunknown mode: invalid methodPRI * HTTP/2.0Not Acceptableno such deviceis a directorytext file busyfile too largetoo many linkslevel 3 haltedlevel 2 haltedprotocol errortoo many userswindow changedprefix length invalid Prefixunexpected EOF.WithDeadline(userArenaStateGC (dedicated)read mem statsupdatemaxprocsgcstoptheworldprofstackdepthtraceallocfreeG..." /* TRUNCATED STRING LITERAL */
            );
  *extraout_RAX_39 = &DAT_00a8a958;
  puVar2 = extraout_RAX_39;
  iVar4 = extraout_RBX_14;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier2();
    *extraout_R11_13 = extraout_RAX_38;
    extraout_R11_13[1] = extraout_RCX_09;
    puVar2 = extraout_RAX_40;
    iVar4 = extraout_RBX_15;
  }
  puVar2[1] = extraout_RAX_38;
  runtime_GOMAXPROCS(0,iVar4);
  runtime_convT64(val,x_00);
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,m_00,in_stack_ffffffffffffe928,&DAT_0075d314);
  *extraout_RAX_42 = &DAT_00a8a958;
  puVar2 = extraout_RAX_42;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier2();
    *extraout_R11_14 = extraout_RAX_41;
    extraout_R11_14[1] = extraout_RCX_10;
    puVar2 = extraout_RAX_43;
  }
  puVar2[1] = extraout_RAX_41;
  ~r0_01.len = (int)in_stack_ffffffffffffe940;
  ~r0_01.array = (uint8 *)in_stack_ffffffffffffe938;
  ~r0_01.cap._0_4_ = in_stack_ffffffffffffe948;
  ~r0_01.cap._4_4_ = uVar9;
  ~r1_00.data = (void *)m.Alloc;
  ~r1_00.tab = local_16b0;
                    /* Unresolved local var: []uint8 b@[???]
                       Unresolved local var: error err@[???] */
  os_ReadFile(in_stack_ffffffffffffe928,~r0_01,~r1_00);
  if (extraout_RDI == 0) {
                    /* Unresolved local var: []string v@[???] */
    runtime_slicebytetostring((runtime_tmpBuf *)0x0,ptr,n_00,in_stack_ffffffffffffe928);
    ~r0_02.len = (int)in_stack_ffffffffffffe940;
    ~r0_02.array = &in_stack_ffffffffffffe938->name;
    ~r0_02.cap._0_4_ = in_stack_ffffffffffffe948;
    ~r0_02.cap._4_4_ = uVar9;
    strings_Fields(in_stack_ffffffffffffe928,~r0_02);
                    /* Unresolved local var: uint64 rss@[???]
                       Unresolved local var: error err@[???] */
    if ((1 < extraout_RBX_16) &&
       (~r1.data = in_stack_ffffffffffffe940,
       ~r1.tab = (internal_abi_ITab *)in_stack_ffffffffffffe938,
       strconv_ParseUint(in_stack_ffffffffffffe928,*(int *)(extraout_RAX_44 + 0x10),
                         *(int *)(extraout_RAX_44 + 0x18),10,~r1), extraout_RBX_17 == 0)) {
      syscall_Getpagesize(~r0_03);
      runtime_convT64(extraout_RAX_45 * ~r0_03,x_01);
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,m_00,in_stack_ffffffffffffe928,
                 "rss_bytesBigEndianWednesdaySeptemberlocaltimefiles,dnsdns,filesipv6-icmpattempts:net/http.HTTP/1.1 HTTP/1.0 <a href=\"See OtherUse ProxyForbiddenNot FoundToo Earlycontinuedinterruptbus errortimerSendpollCachetypelinksprofBlockstackpoolhchanLeafwbufSpansxRegAllocspanSPMCsGC (idle)mSpanDeadinittracescavtracepanicwaitchan sendpreemptedcoroutinesignal 32signal 33signal 34signal 35signal 36signal 37signal 38signal 39signal 40signal 41signal 42signal 43signal 44signal 45signal 46signal 47signal 48signal 49signal 50signal 51signal 52signal 53signal 54signal 55signal 56signal 57signal 58signal 59signal 60signal 61signal 62signal 63signal 64copystackLINUX_2.6finalizer ms cpu,  (forced) wbuf1.n= wbuf2.n= s.limit= s.state= B work ( B exp.)  marked   unmarked in use)\n, size = bad prune, tail = newosprocrecover:  not in [ , goid= ctxt != 0, oldval=, newval= threads=: status= blocked= lockedg=atomicor8 runtime= sigcode= m->curg=(unknown)total < 0traceback (leaked)(durable)} stack=[ gp.goid= lockedm=ML-DSA-44ML-DSA-65ML-DSA-87%s %x %x\nMLKEM1024config_idHandshakein number of type ParseBoolParseUintInheritedcomplex64invalid nreflect: funcargs(bad indirInterfacepclmulqdqrwxrwxrwx244140625ClassINETAuthorityquestions%s %q: %sempty urlimage/bmpimage/gifvideo/mp4image/pngvideo/avifont/woffforwarded[%v = %d]data_flowauthority/cpu.max"
                );
      *extraout_RAX_47 = &DAT_00a8a918;
      puVar2 = extraout_RAX_47;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier2();
        *extraout_R11_15 = extraout_RAX_46;
        extraout_R11_15[1] = extraout_RCX_11;
        puVar2 = extraout_RAX_48;
      }
      puVar2[1] = extraout_RAX_46;
    }
  }
  return;
}

