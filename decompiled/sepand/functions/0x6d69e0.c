// rea decompile_all
// name: main.(*flowQueue).putCarrier
// address: 0x6d69e0
// body: available
// range: 0x6d69e0-0x6d7484 inclusive
// range: 0x6d7486-0x6d74e4 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Ghidra Listing reports a terminal call at 0x6d7480 to 0x41c940 runtime.panicdottypeE (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___flowQueue__putCarrier(main_flowQueue *q,__uint8 packet,int slot,__string flowKey)

{
  container_list_List *pcVar1;
  int *piVar2;
  undefined8 uVar3;
  uint oldCap;
  __uint8 packet_00;
  runtime_slice ~r0;
  time_Time tVar4;
  runtime_slice ~r0_00;
  uint8 *extraout_RAX;
  uint8 *puVar5;
  int *extraout_RAX_00;
  int *extraout_RAX_01;
  int *extraout_RAX_02;
  int *extraout_RAX_03;
  int *extraout_RAX_04;
  int *extraout_RAX_05;
  int *extraout_RAX_06;
  int *extraout_RAX_07;
  main_packetFlow *extraout_RAX_08;
  main_packetFlow *extraout_RAX_09;
  main_packetFlow *pmVar6;
  container_list_Element *extraout_RAX_10;
  container_list_Element *extraout_RAX_11;
  container_list_Element *extraout_RAX_12;
  container_list_Element *extraout_RAX_13;
  container_list_Element *extraout_RAX_14;
  container_list_Element *extraout_RAX_15;
  container_list_Element *extraout_RAX_16;
  container_list_Element *extraout_RAX_17;
  container_list_Element *extraout_RAX_18;
  container_list_Element *extraout_RAX_19;
  container_list_Element *extraout_RAX_20;
  container_list_Element *extraout_RAX_21;
  container_list_Element *pcVar7;
  undefined8 *extraout_RAX_22;
  undefined8 *extraout_RAX_23;
  undefined8 *puVar8;
  uint8 *extraout_RAX_24;
  uint64 extraout_RAX_25;
  main_queuedPacket *extraout_RAX_26;
  main_queuedPacket *extraout_RAX_27;
  main_queuedPacket *pmVar9;
  int *extraout_RAX_28;
  int *extraout_RAX_29;
  int *extraout_RAX_30;
  int in_RCX;
  int extraout_RCX;
  int iVar10;
  int extraout_RCX_00;
  time_Location *extraout_RCX_01;
  int extraout_RCX_02;
  main_flowQueue *pmVar11;
  int extraout_RBX;
  void *~r0_01;
  int extraout_RBX_00;
  int extraout_RBX_01;
  int64 extraout_RBX_02;
  uint newLen;
  uint extraout_RBX_03;
  uint extraout_RBX_04;
  internal_abi_Type *extraout_RBX_05;
  internal_abi_Type *have;
  main_flowQueue *in_RSI;
  main_flowQueue *extraout_RSI;
  container_list_Element *extraout_RSI_00;
  container_list_Element *extraout_RSI_01;
  int extraout_RSI_02;
  int extraout_RSI_03;
  container_list_Element *extraout_RSI_04;
  container_list_Element *pcVar12;
  container_list_Element *extraout_RSI_05;
  container_list_Element *pcVar13;
  int extraout_RSI_06;
  undefined8 extraout_RSI_07;
  void *~r0_02;
  void *extraout_RDI;
  container_list_Element *extraout_RDI_00;
  int extraout_RDI_01;
  main_flowQueue *extraout_RDI_02;
  main_flowQueue *extraout_RDI_03;
  undefined8 *in_R8;
  uint64 uVar14;
  main_flowQueue *extraout_R8;
  main_flowQueue *pmVar15;
  undefined8 extraout_R8_00;
  int extraout_R8_01;
  int extraout_R8_02;
  container_list_Element *extraout_R8_03;
  int extraout_R8_04;
  main_flowQueue *extraout_R8_05;
  int in_R9;
  container_list_List *extraout_R9;
  container_list_List *pcVar16;
  int extraout_R9_00;
  undefined8 extraout_R9_01;
  int extraout_R9_02;
  int extraout_R10;
  int iVar17;
  int extraout_R10_00;
  undefined8 *extraout_R11;
  int *extraout_R11_00;
  int *extraout_R11_01;
  undefined8 *extraout_R11_02;
  undefined8 *extraout_R11_03;
  int *extraout_R11_04;
  int *extraout_R11_05;
  int *extraout_R11_06;
  undefined8 *extraout_R11_07;
  undefined8 *extraout_R11_08;
  undefined8 *extraout_R11_09;
  int *extraout_R11_10;
  int *extraout_R11_11;
  undefined8 *extraout_R11_12;
  undefined8 *extraout_R11_13;
  int iVar18;
  int *piVar19;
  internal_abi_Type *in_R13;
  int unaff_R14;
  main_packetFlow *in_R15;
  int iStack0000000000000038;
  string in_stack_ffffffffffffff20;
  time_Location *in_stack_ffffffffffffff30;
  string in_stack_ffffffffffffff38;
  uint local_a0;
  int key_len;
  uint8 *key_ptr;
  main_packetFlow *local_60;
  container_list_Element *local_58;
  container_list_Element *local_50;
  uint8 *local_48;
  int iStack_40;
  int local_38;
  uint64 uStack_30;
  int64 local_28;
  time_Location *ptStack_20;
  main_queuedPacket *local_18;
  uint8 *local_10;
  
  iStack0000000000000038 = in_R9;
                    /* Unresolved local var: main.packetFlow * flow@[???]
                       Unresolved local var: int evicted@[???]
                       Unresolved local var: int lane@[???]
                       Unresolved local var: int scans@[???]
                       Unresolved local var: string key@[???] */
  while (&local_60 <= *(main_packetFlow ***)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  packet_00.cap = (int)in_stack_ffffffffffffff30;
  packet_00.array = in_stack_ffffffffffffff20.str;
  packet_00.len = in_stack_ffffffffffffff20.len;
  main_packetIdentity(packet_00,in_stack_ffffffffffffff38);
  puVar5 = extraout_RAX;
  if (iStack0000000000000038 == 0) {
    iVar18 = extraout_RBX;
  }
  else {
    iVar18 = in_R8[1];
    if (iVar18 == 0) {
      iVar18 = extraout_RBX;
    }
    else {
      puVar5 = (uint8 *)*in_R8;
    }
  }
  if (q->limits[in_RSI == (main_flowQueue *)0x1] < in_RCX) {
    runtime_mapassign_faststr
              ((internal_abi_MapType *)&DAT_00a6b890,(internal_runtime_maps_Map *)q->drops,
               in_stack_ffffffffffffff20,&DAT_0075bd6b);
    *extraout_RAX_00 = *extraout_RAX_00 + 1;
    if ((main_flowQueue *)0x2 < in_RSI) {
      runtime_panicBounds();
      iVar10 = extraout_RCX;
      pmVar11 = in_RSI;
      iVar17 = extraout_R10;
      goto LAB_006d6b56;
    }
    q->slotDrops[(int)in_RSI] = q->slotDrops[(int)in_RSI] + 1;
    if (in_RSI == (main_flowQueue *)0x1) {
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b890,(internal_runtime_maps_Map *)q->laneDrops,
                 in_stack_ffffffffffffff20,
                 "priority_overflownative_send_lanesflow_queue_limitsbulk_target_bytesreflect.Value.IntTime.AppendText: corrupt zip file fractional second0123456789ABCDEFX0123456789abcdefxTransfer-EncodingIf-Modified-Sincemessage too largeunencrypted_http2Moved PermanentlyFailed DependencyToo Many Requestspidfd_send_signalinternal/runtime/truncated profilemalformed profileexec format errorpermission deniedno data availablestale file handlewrong medium typecontainermaxprocsgoroutine profileAllThreadsSyscallGC assist markingselect (no cases)sync.RWMutex.Lockwait for GC cycletrace proc statusSIGINT: interruptSIGBUS: bus errorSIGCONT: continuesync.(*Cond).Wait: missing method invalid addrBytesinvalid wordBytesnotetsleepg on g0bad TinySizeClassimmortal metadataruntime: pointer g already scannedmark - bad statusscanObject n == 0swept cached spanmarkBits overflowruntime: summary[runtime: level = , p.searchAddr = futexwakeup addr=, 0, {interval: {ns}}, nil) errno=results: got {r1=removed GODEBUG \"thread exhaustionlocked m0 woke upentersyscallblock spinningthreads=gp.waiting != niltaggedPointerPackunknown caller pcstack: frame={sp:trace arena allocruntime: nameOff runtime: typeOff runtime: textOff decryption failedhandshake failureillegal parametermissing extensionunrecognized nameat start of valueinvalid bit size unknown type kind has invalid namereflect: call of reflect.Value.Capreflect.Value.Lenreflect: New(nil)1192092895507812559604644775390625 from a write of urlmaxqueryparamsmultipartmaxpartsinvalid stream IDNewConnContextKeyCOMPRESSION_ERRORENHANCE_YOUR_CALMHTTP_1_1_REQUIREDHEADER_TABLE_SIZEframe_ping_lengthtruncated headersbogus greeting %qreset_idle_streamtransfer-encodingwinreadlinkvolume/etc/ssl/cert.peminvalid BMPStringinvalid IA5Stringunexpected resultunsupported curve060102150405Z0700BUG: invalid kindAppendText methodunknown option %Tif-modified-sincex-forwarded-proto%%!%c(big.Int=%s)divisor too largeinteger too largeKAS-ECC-SSC P-256mlkem: PCT failedinvalid pool HELLOcarrier_sent_bytesinvalid shape ratepage exceeds boundacti..." /* TRUNCATED STRING LITERAL */
                );
      *extraout_RAX_02 = *extraout_RAX_02 + 1;
    }
    else {
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b890,(internal_runtime_maps_Map *)q->laneDrops,
                 in_stack_ffffffffffffff20,
                 "bulk_overflowrouter closeddrain_ewma_msbulk_carrierscarrier_slotsgo_heap_bytesgo_goroutinesnot available/etc/zoneinfoparsing time  out of rangeunknown unit  is too largeUsage of %s:\n (default %q) (default %v)lame referral/etc/servicesAuthorizationCache-ControlLast-ModifiedContent-RangeAccept-RangesIf-None-MatchReset ContentLoop Detectedlevel 3 resetexchange fulltimer expiredsrmount errorpower failurewakeableSleepprofMemActiveprofMemFuturetraceStackTabexecRInternaltestRInternalGC sweep waitsynctest.WaitSIGQUIT: quitSIGKILL: killout of memory is nil, not value method heap metadata span.base()=bad flushGen created at: \n, not pointer != sweepgen  MB globals,  work.nproc=  nStackRoots= flushedWork double unlock s.spanclass=GC span queue MB) workers=min too large-byte block (runtime: val=runtime: seq= failed with timer_settimefatal error: runtime: gp=  idlethreads= syscalltick=load64 failedxadd64 failedxchg64 failedmp.g0 stack [nil stackbase}\n\tsched={pc:, gp->status= pluginpath= : unknown pc  called from runtime: pid=tlsmaxrsasizeaccess denieduser canceledPKCS1WithSHA1ECDSAWithSHA1cipher_suitesCLIENT_RANDOMmaster secretkey expansioninvalid base dalTLDpSugct?3814697265625unknown errorname too long in host nameWINDOW_UPDATESTREAM_CLOSEDCONNECT_ERROR[FrameHeader unknown timersend_too_muchpath too longcrypto/subtlegocacheverifyhtml/templateinstallgorootinvalid ASN.1SHA256-RSAPSSSHA384-RSAPSSSHA512-RSAPSSemail addresstrailing dataSSL_CERT_FILEbad IV lengthMLKEM768-P256shared_secretinvalid UTF-8MarshalJSONTogzip, deflateaccept-rangesauthorizationcache-controlcontent-rangeif-none-matchlast-modifiedempty integerunsupported: HMAC-SHA2-256#failfipscastHKDF-SHA2-256carrier_epochsadaptive_queueContent-Lengthattached_total: extra text: /etc/protocolsinternal errorunknown mode: invalid methodPRI * HTTP/2.0Not Acceptableno such deviceis a directorytext file busyfile too largetoo many linkslevel 3 haltedlevel 2 haltedprotocol errortoo many userswindow changedprefix length invalid Prefixunexpected EOF.WithDeadline(userArenaStateGC (ded..." /* TRUNCATED STRING LITERAL */
                );
      *extraout_RAX_01 = *extraout_RAX_01 + 1;
    }
    return;
  }
  iVar10 = 0;
  iVar17 = 0;
  local_a0 = (uint)(in_RSI == (main_flowQueue *)0x1);
  key_len = iVar18;
  key_ptr = puVar5;
  while (q->limits[local_a0] < q->bytes[local_a0] + in_RCX) {
    if (q->flows[local_a0] == (map_string__main_packetFlow)0x0) {
      uVar14 = 0;
    }
    else {
      uVar14 = q->flows[local_a0]->used;
    }
    if ((0x3f < iVar10) || (iVar17 = uVar14 + iVar17, 0x1000 < iVar17)) {
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b890,(internal_runtime_maps_Map *)q->drops,
                 in_stack_ffffffffffffff20,&DAT_0075bd6b);
      *extraout_RAX_03 = *extraout_RAX_03 + 1;
      if (in_RSI < (main_flowQueue *)0x3) {
        q->slotDrops[(int)in_RSI] = q->slotDrops[(int)in_RSI] + 1;
        if (in_RSI == (main_flowQueue *)0x1) {
          runtime_mapassign_faststr
                    ((internal_abi_MapType *)&DAT_00a6b890,(internal_runtime_maps_Map *)q->laneDrops
                     ,in_stack_ffffffffffffff20,
                     "priority_overflownative_send_lanesflow_queue_limitsbulk_target_bytesreflect.Value.IntTime.AppendText: corrupt zip file fractional second0123456789ABCDEFX0123456789abcdefxTransfer-EncodingIf-Modified-Sincemessage too largeunencrypted_http2Moved PermanentlyFailed DependencyToo Many Requestspidfd_send_signalinternal/runtime/truncated profilemalformed profileexec format errorpermission deniedno data availablestale file handlewrong medium typecontainermaxprocsgoroutine profileAllThreadsSyscallGC assist markingselect (no cases)sync.RWMutex.Lockwait for GC cycletrace proc statusSIGINT: interruptSIGBUS: bus errorSIGCONT: continuesync.(*Cond).Wait: missing method invalid addrBytesinvalid wordBytesnotetsleepg on g0bad TinySizeClassimmortal metadataruntime: pointer g already scannedmark - bad statusscanObject n == 0swept cached spanmarkBits overflowruntime: summary[runtime: level = , p.searchAddr = futexwakeup addr=, 0, {interval: {ns}}, nil) errno=results: got {r1=removed GODEBUG \"thread exhaustionlocked m0 woke upentersyscallblock spinningthreads=gp.waiting != niltaggedPointerPackunknown caller pcstack: frame={sp:trace arena allocruntime: nameOff runtime: typeOff runtime: textOff decryption failedhandshake failureillegal parametermissing extensionunrecognized nameat start of valueinvalid bit size unknown type kind has invalid namereflect: call of reflect.Value.Capreflect.Value.Lenreflect: New(nil)1192092895507812559604644775390625 from a write of urlmaxqueryparamsmultipartmaxpartsinvalid stream IDNewConnContextKeyCOMPRESSION_ERRORENHANCE_YOUR_CALMHTTP_1_1_REQUIREDHEADER_TABLE_SIZEframe_ping_lengthtruncated headersbogus greeting %qreset_idle_streamtransfer-encodingwinreadlinkvolume/etc/ssl/cert.peminvalid BMPStringinvalid IA5Stringunexpected resultunsupported curve060102150405Z0700BUG: invalid kindAppendText methodunknown option %Tif-modified-sincex-forwarded-proto%%!%c(big.Int=%s)divisor too largeinteger too largeKAS-ECC-SSC P-256mlkem: PCT failedinvalid pool HELLOcarrier_sent_bytesinvalid shape ratepage exceeds boundacti..." /* TRUNCATED STRING LITERAL */
                    );
          *extraout_RAX_05 = *extraout_RAX_05 + 1;
        }
        else {
          runtime_mapassign_faststr
                    ((internal_abi_MapType *)&DAT_00a6b890,(internal_runtime_maps_Map *)q->laneDrops
                     ,in_stack_ffffffffffffff20,
                     "bulk_overflowrouter closeddrain_ewma_msbulk_carrierscarrier_slotsgo_heap_bytesgo_goroutinesnot available/etc/zoneinfoparsing time  out of rangeunknown unit  is too largeUsage of %s:\n (default %q) (default %v)lame referral/etc/servicesAuthorizationCache-ControlLast-ModifiedContent-RangeAccept-RangesIf-None-MatchReset ContentLoop Detectedlevel 3 resetexchange fulltimer expiredsrmount errorpower failurewakeableSleepprofMemActiveprofMemFuturetraceStackTabexecRInternaltestRInternalGC sweep waitsynctest.WaitSIGQUIT: quitSIGKILL: killout of memory is nil, not value method heap metadata span.base()=bad flushGen created at: \n, not pointer != sweepgen  MB globals,  work.nproc=  nStackRoots= flushedWork double unlock s.spanclass=GC span queue MB) workers=min too large-byte block (runtime: val=runtime: seq= failed with timer_settimefatal error: runtime: gp=  idlethreads= syscalltick=load64 failedxadd64 failedxchg64 failedmp.g0 stack [nil stackbase}\n\tsched={pc:, gp->status= pluginpath= : unknown pc  called from runtime: pid=tlsmaxrsasizeaccess denieduser canceledPKCS1WithSHA1ECDSAWithSHA1cipher_suitesCLIENT_RANDOMmaster secretkey expansioninvalid base dalTLDpSugct?3814697265625unknown errorname too long in host nameWINDOW_UPDATESTREAM_CLOSEDCONNECT_ERROR[FrameHeader unknown timersend_too_muchpath too longcrypto/subtlegocacheverifyhtml/templateinstallgorootinvalid ASN.1SHA256-RSAPSSSHA384-RSAPSSSHA512-RSAPSSemail addresstrailing dataSSL_CERT_FILEbad IV lengthMLKEM768-P256shared_secretinvalid UTF-8MarshalJSONTogzip, deflateaccept-rangesauthorizationcache-controlcontent-rangeif-none-matchlast-modifiedempty integerunsupported: HMAC-SHA2-256#failfipscastHKDF-SHA2-256carrier_epochsadaptive_queueContent-Lengthattached_total: extra text: /etc/protocolsinternal errorunknown mode: invalid methodPRI * HTTP/2.0Not Acceptableno such deviceis a directorytext file busyfile too largetoo many linkslevel 3 haltedlevel 2 haltedprotocol errortoo many userswindow changedprefix length invalid Prefixunexpected EOF.WithDeadline(userArenaStateGC (ded..." /* TRUNCATED STRING LITERAL */
                    );
          *extraout_RAX_04 = *extraout_RAX_04 + 1;
        }
        return;
      }
      goto LAB_006d746a;
    }
                    /* Unresolved local var: container/list.Element * item@[???] */
    iVar18 = 0;
    if (in_RSI == (main_flowQueue *)0x1) {
      iVar18 = 0x30;
    }
    if (*(int *)((int)&q->arrival[0].len + iVar18) == 0) {
      piVar19 = (int *)0x0;
    }
    else {
      piVar19 = *(int **)((int)&q->arrival[0].root.next + iVar18);
    }
    in_R15 = (main_packetFlow *)0x0;
    while (in_R13 = (internal_abi_Type *)0x30, pmVar11 = q, piVar19 != (int *)0x0) {
      have = (internal_abi_Type *)piVar19[3];
      in_R13 = (internal_abi_Type *)&DAT_00a488a8;
      if (have != (internal_abi_Type *)&DAT_00a488a8) goto LAB_006d746f;
      pmVar6 = (main_packetFlow *)piVar19[4];
      if ((in_R15 != (main_packetFlow *)0x0) && (pmVar6->bytes <= in_R15->bytes)) {
        pmVar6 = in_R15;
      }
      piVar2 = piVar19 + 2;
                    /* Unresolved local var: container/list.Element * p@[???] */
      if ((*piVar2 == 0) || (piVar19 = (int *)*piVar19, (int *)*piVar2 == piVar19)) {
        piVar19 = (int *)0x0;
      }
      in_R15 = pmVar6;
    }
LAB_006d6b56:
                    /* Unresolved local var: int count@[???]
                       Unresolved local var: main.packetFlow * fattest@[???] */
    main___flowQueue__drop(pmVar11,in_R15->slot,in_R15,in_stack_ffffffffffffff20);
    iVar10 = iVar10 + 1;
  }
  runtime_mapaccess1_faststr
            ((internal_abi_MapType *)&DAT_00a6ab48,(internal_runtime_maps_Map *)q->flows[local_a0],
             in_stack_ffffffffffffff20,key_ptr);
  if ((main_packetFlow *)*extraout_RAX_06 == (main_packetFlow *)0x0) {
    if (q->flows[local_a0] == (map_string__main_packetFlow)0x0) {
      uVar14 = 0;
    }
    else {
      uVar14 = q->flows[local_a0]->used;
    }
    if (0x3ff < (int)uVar14) {
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b890,(internal_runtime_maps_Map *)q->drops,
                 in_stack_ffffffffffffff20,
                 "flowsbulk_writeflushbulk0bulk1<nil>MarchAprilmonthLocalfalsevaluefloat  -%sErrorlinuxfileshttpsimap2imap3imapspop3shostsclose&amp;&#34;&#39;RangeHTTP1HTTP2HTTP3%s %qAllowFoundchmodlstatcount (at defersweeptestRtestWexecWhchanexecRschedsudogtimergscanmheaptracepanicsleepslicegcing MB,  got= ...\n objs max=scav  ptr ] = (trap:init  ms, fault and  tab= tag= top=[...], fp:tls: SSLv3Early via arrayGreekint16int32int64uint8Slotssse41sse42ssse31562578125ClassparseRealmutf-8%s*%d:pathSHA-1P-224P-256P-384P-521ECDSA%s@%s, \n\r\tBUG:  from into with,\\\'\"`rangebad nconfigtun-fd%d:%d;SundayMondayFridayAugustminutesecondtime: GOROOTstring\n    \tStringFormat[]bytenetdnsdomaingophertelnetlisten.onionip+netsocketspliceacceptunusedactiveclosedCookiePragmaExpect</a>.\nLockedreadatTMPDIRrenameremovehangupkilledallow"
                );
      *extraout_RAX_07 = *extraout_RAX_07 + 1;
      if (in_RSI < (main_flowQueue *)0x3) {
        q->slotDrops[(int)in_RSI] = q->slotDrops[(int)in_RSI] + 1;
        return;
      }
      goto LAB_006d7465;
    }
    runtime_newobject((internal_abi_Type *)&DAT_00ac2400,~r0_01);
    (extraout_RAX_08->key).len = key_len;
    pmVar6 = extraout_RAX_08;
    if (runtime_writeBarrier._0_4_ != 0) {
      runtime_gcWriteBarrier1();
      *extraout_R11 = key_ptr;
      pmVar6 = extraout_RAX_09;
    }
    (pmVar6->key).str = key_ptr;
    pmVar6->slot = (int)in_RSI;
    pmVar6->deficit = 0x578;
    if (in_RSI < (main_flowQueue *)0x3) {
      ~r0_02 = (void *)((int)in_RSI * 0x30);
      pcVar1 = (container_list_List *)((int)~r0_02 + (int)(q->flows + 2));
      pmVar15 = q;
      pmVar11 = in_RSI;
      local_60 = pmVar6;
      if (q->order[(int)in_RSI].root.next == (container_list_Element *)0x0) {
        pcVar16 = (container_list_List *)((int)~r0_02 + (int)(q->flows + 2));
        if (runtime_writeBarrier._0_4_ != 0) {
          pcVar7 = q->order[(int)in_RSI].root.prev;
          runtime_gcWriteBarrier3();
          *extraout_R11_00 = (int)extraout_R9;
          extraout_R11_00[1] = extraout_RBX_00;
          extraout_R11_00[2] = (int)pcVar7;
          ~r0_02 = extraout_RDI;
          pmVar15 = extraout_R8;
          pcVar16 = extraout_R9;
          pmVar11 = extraout_RSI;
        }
        *(container_list_List **)((int)&pmVar15->order[0].root.next + (int)~r0_02) = pcVar16;
        *(container_list_List **)((int)&pmVar15->order[0].root.prev + (int)~r0_02) = pcVar16;
        *(undefined8 *)((int)&pmVar15->order[0].len + (int)~r0_02) = 0;
      }
      iVar18 = 0;
      if (pmVar11 == (main_flowQueue *)0x1) {
        iVar18 = 0x30;
      }
      pcVar16 = (container_list_List *)((int)&pmVar15->arrival[0].root.next + iVar18);
      local_50 = *(container_list_Element **)((int)&pmVar15->order[0].root.prev + (int)~r0_02);
      runtime_mallocgcSmallScanNoHeaderSC5(0x28,(internal_abi_Type *)&DAT_00ab21a8,true,~r0_02);
      (extraout_RAX_10->Value)._type = (internal_abi_Type *)&DAT_00a488a8;
      pcVar7 = extraout_RAX_10;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier1();
        *extraout_R11_01 = (int)local_60;
        pcVar7 = extraout_RAX_11;
      }
      pmVar6 = local_60;
      (pcVar7->Value).data = local_60;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier1();
        *extraout_R11_02 = local_50;
        pcVar7 = extraout_RAX_12;
      }
      pcVar7->prev = local_50;
      pcVar13 = local_50->next;
      pcVar12 = local_50;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier3();
        *extraout_R11_03 = extraout_RDI_00;
        extraout_R11_03[1] = extraout_RAX_13;
        extraout_R11_03[2] = extraout_R8_00;
        pcVar7 = extraout_RAX_13;
        pcVar12 = extraout_RSI_00;
        pcVar13 = extraout_RDI_00;
      }
      pcVar7->next = pcVar13;
      pcVar12->next = pcVar7;
      pcVar13 = pcVar7->next;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier4();
        *extraout_R11_04 = (int)extraout_RAX_14;
        extraout_R11_04[1] = extraout_RDI_01;
        extraout_R11_04[2] = (int)pcVar1;
        extraout_R11_04[3] = extraout_R8_01;
        pcVar7 = extraout_RAX_14;
        pcVar13 = extraout_RSI_01;
      }
      pcVar13->prev = pcVar7;
      pcVar7->list = pcVar1;
      piVar19 = (int *)((int)&q->order[0].len + (int)~r0_02);
      *piVar19 = *piVar19 + 1;
      pmVar11 = q;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier2();
        *extraout_R11_05 = (int)extraout_RAX_15;
        extraout_R11_05[1] = extraout_RSI_02;
        pcVar7 = extraout_RAX_15;
        pmVar11 = extraout_RDI_02;
      }
      pmVar6->order = pcVar7;
      iVar10 = iVar18;
      if (*(int *)((int)&pmVar11->arrival[0].root.next + iVar18) == 0) {
        iVar17 = (int)&pmVar11->arrival[0].root.next + iVar18;
        if (runtime_writeBarrier._0_4_ != 0) {
          runtime_gcWriteBarrier3();
          *extraout_R11_06 = extraout_R8_02;
          extraout_R11_06[1] = extraout_R9_00;
          extraout_R11_06[2] = extraout_R10_00;
          iVar10 = extraout_RSI_03;
          pmVar11 = extraout_RDI_03;
          iVar17 = extraout_R8_02;
        }
        *(int *)((int)&pmVar11->arrival[0].root.next + iVar10) = iVar17;
        *(int *)((int)&pmVar11->arrival[0].root.prev + iVar10) = iVar17;
        *(undefined8 *)((int)&pmVar11->arrival[0].len + iVar10) = 0;
      }
      local_58 = *(container_list_Element **)((int)&pmVar11->arrival[0].root.prev + iVar10);
      runtime_mallocgcSmallScanNoHeaderSC5(0x28,(internal_abi_Type *)&DAT_00ab21a8,true,pmVar11);
      (extraout_RAX_16->Value)._type = (internal_abi_Type *)&DAT_00a488a8;
      pcVar7 = extraout_RAX_16;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier1();
        *extraout_R11_07 = local_60;
        pcVar7 = extraout_RAX_17;
      }
      pmVar6 = local_60;
      (pcVar7->Value).data = local_60;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier1();
        *extraout_R11_08 = local_58;
        pcVar7 = extraout_RAX_18;
      }
      pcVar7->prev = local_58;
      pcVar13 = local_58->next;
      pcVar12 = local_58;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier3();
        *extraout_R11_09 = extraout_R8_03;
        extraout_R11_09[1] = extraout_RAX_19;
        extraout_R11_09[2] = extraout_R9_01;
        pcVar7 = extraout_RAX_19;
        pcVar12 = extraout_RSI_04;
        pcVar13 = extraout_R8_03;
      }
      pcVar7->next = pcVar13;
      pcVar12->next = pcVar7;
      pcVar13 = pcVar7->next;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier4();
        *extraout_R11_10 = (int)extraout_RAX_20;
        extraout_R11_10[1] = extraout_R8_04;
        extraout_R11_10[2] = (int)pcVar16;
        extraout_R11_10[3] = extraout_R9_02;
        pcVar7 = extraout_RAX_20;
        pcVar13 = extraout_RSI_05;
      }
      pcVar13->prev = pcVar7;
      pcVar7->list = pcVar16;
      piVar19 = (int *)((int)&q->arrival[0].len + iVar18);
      *piVar19 = *piVar19 + 1;
      pmVar11 = q;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier2();
        *extraout_R11_11 = (int)extraout_RAX_21;
        extraout_R11_11[1] = extraout_RSI_06;
        pcVar7 = extraout_RAX_21;
        pmVar11 = extraout_R8_05;
      }
      pmVar6->arrival = pcVar7;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6ab48,
                 (internal_runtime_maps_Map *)pmVar11->flows[local_a0],in_stack_ffffffffffffff20,
                 key_ptr);
      puVar8 = extraout_RAX_22;
      if (runtime_writeBarrier._0_4_ != 0) {
        uVar3 = *extraout_RAX_22;
        runtime_gcWriteBarrier2();
        *extraout_R11_12 = local_60;
        extraout_R11_12[1] = uVar3;
        puVar8 = extraout_RAX_23;
      }
      *puVar8 = local_60;
      pmVar6 = local_60;
      goto LAB_006d71a2;
    }
  }
  else {
    pmVar6 = (main_packetFlow *)*extraout_RAX_06;
LAB_006d71a2:
    if ((main_flowQueue *)pmVar6->slot == in_RSI) {
      local_60 = pmVar6;
      if (in_RCX == 0) {
        local_10 = (uint8 *)0x0;
        local_38 = 0;
        iStack_40 = 0;
      }
      else {
        ~r0.cap = (int)in_stack_ffffffffffffff30;
        ~r0.array = in_stack_ffffffffffffff20.str;
        ~r0.len = in_stack_ffffffffffffff20.len;
        runtime_growslice((void *)0x0,in_RCX,0,in_RCX,(internal_abi_Type *)&DAT_00a8a798,~r0);
        local_10 = extraout_RAX_24;
        local_38 = extraout_RCX_00;
        iStack_40 = extraout_RBX_01;
      }
      runtime_memmove();
      tVar4.loc = in_stack_ffffffffffffff30;
      tVar4.wall = (uint64)in_stack_ffffffffffffff20.str;
      tVar4.ext = in_stack_ffffffffffffff20.len;
      (**q->now)(tVar4);
      local_48 = local_10;
      oldCap = (local_60->packets).cap;
      newLen = (local_60->packets).len + 1;
      pmVar9 = (local_60->packets).array;
      pmVar6 = local_60;
      uStack_30 = extraout_RAX_25;
      local_28 = extraout_RBX_02;
      ptStack_20 = extraout_RCX_01;
      if (oldCap < newLen) {
        ~r0_00.cap = (int)in_stack_ffffffffffffff30;
        ~r0_00.array = in_stack_ffffffffffffff20.str;
        ~r0_00.len = in_stack_ffffffffffffff20.len;
        runtime_growslice(pmVar9,newLen,oldCap,1,(internal_abi_Type *)&DAT_00aa0aa8,~r0_00);
        pmVar6 = local_60;
        (local_60->packets).cap = extraout_RCX_02;
        pmVar9 = extraout_RAX_26;
        newLen = extraout_RBX_03;
        if (runtime_writeBarrier._0_4_ != 0) {
          runtime_gcWriteBarrier2();
          *extraout_R11_13 = extraout_RAX_27;
          extraout_R11_13[1] = extraout_RSI_07;
          pmVar9 = extraout_RAX_27;
          newLen = extraout_RBX_04;
        }
        (pmVar6->packets).array = pmVar9;
      }
      (pmVar6->packets).len = newLen;
      pmVar9 = pmVar9 + (newLen - 1);
      if (runtime_writeBarrier._0_4_ != 0) {
        local_18 = pmVar9;
        runtime_wbMove((internal_abi_Type *)&DAT_00aa0aa8,pmVar9,&local_48);
        pmVar6 = local_60;
        pmVar9 = local_18;
      }
      (pmVar9->data).array = local_48;
      (pmVar9->data).len = iStack_40;
      (pmVar9->data).cap = local_38;
      (pmVar9->at).wall = uStack_30;
      (pmVar9->at).ext = local_28;
      (pmVar9->at).loc = ptStack_20;
      pmVar6->bytes = pmVar6->bytes + in_RCX;
      q->bytes[local_a0] = q->bytes[local_a0] + in_RCX;
      if (in_RSI < (main_flowQueue *)0x3) {
        q->slotBytes[(int)in_RSI] = q->slotBytes[(int)in_RSI] + in_RCX;
        iVar10 = q->bytes[0] + q->bytes[1];
        iVar18 = q->peak;
        if (q->peak < iVar10) {
          iVar18 = iVar10;
        }
        q->peak = iVar18;
        if ((pmVar6->packets).len - pmVar6->head == 1) {
          main___flowQueue__headChanged(q,(int)in_RSI,pmVar6);
        }
        return;
      }
    }
    else {
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b890,(internal_runtime_maps_Map *)q->drops,
                 in_stack_ffffffffffffff20,&DAT_0075bd6b);
      *extraout_RAX_28 = *extraout_RAX_28 + 1;
      if (in_RSI < (main_flowQueue *)0x3) {
        q->slotDrops[(int)in_RSI] = q->slotDrops[(int)in_RSI] + 1;
        if (in_RSI == (main_flowQueue *)0x1) {
          runtime_mapassign_faststr
                    ((internal_abi_MapType *)&DAT_00a6b890,(internal_runtime_maps_Map *)q->laneDrops
                     ,in_stack_ffffffffffffff20,
                     "priority_overflownative_send_lanesflow_queue_limitsbulk_target_bytesreflect.Value.IntTime.AppendText: corrupt zip file fractional second0123456789ABCDEFX0123456789abcdefxTransfer-EncodingIf-Modified-Sincemessage too largeunencrypted_http2Moved PermanentlyFailed DependencyToo Many Requestspidfd_send_signalinternal/runtime/truncated profilemalformed profileexec format errorpermission deniedno data availablestale file handlewrong medium typecontainermaxprocsgoroutine profileAllThreadsSyscallGC assist markingselect (no cases)sync.RWMutex.Lockwait for GC cycletrace proc statusSIGINT: interruptSIGBUS: bus errorSIGCONT: continuesync.(*Cond).Wait: missing method invalid addrBytesinvalid wordBytesnotetsleepg on g0bad TinySizeClassimmortal metadataruntime: pointer g already scannedmark - bad statusscanObject n == 0swept cached spanmarkBits overflowruntime: summary[runtime: level = , p.searchAddr = futexwakeup addr=, 0, {interval: {ns}}, nil) errno=results: got {r1=removed GODEBUG \"thread exhaustionlocked m0 woke upentersyscallblock spinningthreads=gp.waiting != niltaggedPointerPackunknown caller pcstack: frame={sp:trace arena allocruntime: nameOff runtime: typeOff runtime: textOff decryption failedhandshake failureillegal parametermissing extensionunrecognized nameat start of valueinvalid bit size unknown type kind has invalid namereflect: call of reflect.Value.Capreflect.Value.Lenreflect: New(nil)1192092895507812559604644775390625 from a write of urlmaxqueryparamsmultipartmaxpartsinvalid stream IDNewConnContextKeyCOMPRESSION_ERRORENHANCE_YOUR_CALMHTTP_1_1_REQUIREDHEADER_TABLE_SIZEframe_ping_lengthtruncated headersbogus greeting %qreset_idle_streamtransfer-encodingwinreadlinkvolume/etc/ssl/cert.peminvalid BMPStringinvalid IA5Stringunexpected resultunsupported curve060102150405Z0700BUG: invalid kindAppendText methodunknown option %Tif-modified-sincex-forwarded-proto%%!%c(big.Int=%s)divisor too largeinteger too largeKAS-ECC-SSC P-256mlkem: PCT failedinvalid pool HELLOcarrier_sent_bytesinvalid shape ratepage exceeds boundacti..." /* TRUNCATED STRING LITERAL */
                    );
          *extraout_RAX_30 = *extraout_RAX_30 + 1;
        }
        else {
          runtime_mapassign_faststr
                    ((internal_abi_MapType *)&DAT_00a6b890,(internal_runtime_maps_Map *)q->laneDrops
                     ,in_stack_ffffffffffffff20,
                     "bulk_overflowrouter closeddrain_ewma_msbulk_carrierscarrier_slotsgo_heap_bytesgo_goroutinesnot available/etc/zoneinfoparsing time  out of rangeunknown unit  is too largeUsage of %s:\n (default %q) (default %v)lame referral/etc/servicesAuthorizationCache-ControlLast-ModifiedContent-RangeAccept-RangesIf-None-MatchReset ContentLoop Detectedlevel 3 resetexchange fulltimer expiredsrmount errorpower failurewakeableSleepprofMemActiveprofMemFuturetraceStackTabexecRInternaltestRInternalGC sweep waitsynctest.WaitSIGQUIT: quitSIGKILL: killout of memory is nil, not value method heap metadata span.base()=bad flushGen created at: \n, not pointer != sweepgen  MB globals,  work.nproc=  nStackRoots= flushedWork double unlock s.spanclass=GC span queue MB) workers=min too large-byte block (runtime: val=runtime: seq= failed with timer_settimefatal error: runtime: gp=  idlethreads= syscalltick=load64 failedxadd64 failedxchg64 failedmp.g0 stack [nil stackbase}\n\tsched={pc:, gp->status= pluginpath= : unknown pc  called from runtime: pid=tlsmaxrsasizeaccess denieduser canceledPKCS1WithSHA1ECDSAWithSHA1cipher_suitesCLIENT_RANDOMmaster secretkey expansioninvalid base dalTLDpSugct?3814697265625unknown errorname too long in host nameWINDOW_UPDATESTREAM_CLOSEDCONNECT_ERROR[FrameHeader unknown timersend_too_muchpath too longcrypto/subtlegocacheverifyhtml/templateinstallgorootinvalid ASN.1SHA256-RSAPSSSHA384-RSAPSSSHA512-RSAPSSemail addresstrailing dataSSL_CERT_FILEbad IV lengthMLKEM768-P256shared_secretinvalid UTF-8MarshalJSONTogzip, deflateaccept-rangesauthorizationcache-controlcontent-rangeif-none-matchlast-modifiedempty integerunsupported: HMAC-SHA2-256#failfipscastHKDF-SHA2-256carrier_epochsadaptive_queueContent-Lengthattached_total: extra text: /etc/protocolsinternal errorunknown mode: invalid methodPRI * HTTP/2.0Not Acceptableno such deviceis a directorytext file busyfile too largetoo many linkslevel 3 haltedlevel 2 haltedprotocol errortoo many userswindow changedprefix length invalid Prefixunexpected EOF.WithDeadline(userArenaStateGC (ded..." /* TRUNCATED STRING LITERAL */
                    );
          *extraout_RAX_29 = *extraout_RAX_29 + 1;
        }
        return;
      }
      runtime_panicBounds();
    }
    runtime_panicBounds();
  }
  runtime_panicBounds();
LAB_006d7465:
  runtime_panicBounds();
LAB_006d746a:
  runtime_panicBounds();
  have = extraout_RBX_05;
LAB_006d746f:
                    /* WARNING: Subroutine does not return */
  runtime_panicdottypeE(have,in_R13,(internal_abi_Type *)&DAT_00a8ef88);
}

