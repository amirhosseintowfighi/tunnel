// rea decompile_all
// name: main.(*flowQueue).headChanged
// address: 0x6d6080
// body: available
// range: 0x6d6080-0x6d63ed inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___flowQueue__headChanged(main_flowQueue *q,int lane,main_packetFlow *flow)

{
  uint uVar1;
  main_queuedPacket *pmVar2;
  byte *pbVar3;
  undefined8 uVar4;
  main_flowQueue *extraout_RAX;
  main_flowQueue *extraout_RAX_00;
  main_flowQueue *extraout_RAX_01;
  int *extraout_RAX_02;
  int *extraout_RAX_03;
  int *extraout_RAX_04;
  int *extraout_RAX_05;
  int *extraout_RAX_06;
  int *extraout_RAX_07;
  int *piVar5;
  main_flowQueue *extraout_RAX_08;
  main_packetFlow *extraout_RCX;
  main_packetFlow *extraout_RCX_00;
  main_packetFlow *extraout_RCX_01;
  int extraout_RCX_02;
  int extraout_RCX_03;
  int extraout_RCX_04;
  int extraout_RCX_05;
  main_packetFlow *extraout_RCX_06;
  container_list_Element *pcVar6;
  int *piVar7;
  int extraout_RBX;
  int extraout_RBX_00;
  int extraout_RBX_01;
  int extraout_RBX_02;
  int iVar8;
  undefined8 extraout_RBX_03;
  int iVar9;
  int extraout_RBX_04;
  undefined1 *puVar10;
  undefined1 *unaff_RBP;
  undefined1 *puVar11;
  container_list_List *extraout_RSI;
  container_list_List *extraout_RSI_00;
  container_list_List *pcVar12;
  int iVar13;
  undefined8 extraout_RSI_01;
  int extraout_RSI_02;
  undefined8 extraout_RSI_03;
  container_list_Element *extraout_RDI;
  container_list_Element *extraout_RDI_00;
  container_list_Element *pcVar14;
  void *extraout_RDI_01;
  void *~r0;
  container_list_Element *extraout_R8;
  container_list_Element *extraout_R8_00;
  container_list_Element *pcVar15;
  uint uVar16;
  undefined8 extraout_R9;
  undefined8 extraout_R9_00;
  undefined8 extraout_R10;
  undefined8 *extraout_R11;
  undefined8 *extraout_R11_00;
  undefined8 *extraout_R11_01;
  undefined8 *extraout_R11_02;
  int *extraout_R11_03;
  undefined8 *extraout_R11_04;
  int *extraout_R11_05;
  undefined8 *extraout_R11_06;
  undefined8 *extraout_R11_07;
  int unaff_R14;
  container_list_Element *in_XMM15_Qa;
  container_list_Element *in_XMM15_Qb;
  
  do {
    puVar10 = (undefined1 *)register0x00000020;
    puVar11 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < register0x00000020) {
      puVar11 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      if (lane == 1) {
        return;
      }
      pcVar6 = flow->acknowledgment;
      if (pcVar6 != (container_list_Element *)0x0) {
        if (lane == 2) {
          pcVar12 = &q->extraAcks;
        }
        else {
          pcVar12 = &q->acks;
        }
        if (pcVar6->list == pcVar12) {
          pcVar14 = pcVar6->prev;
          pcVar15 = pcVar6->next;
          if (runtime_writeBarrier._0_4_ != 0) {
            *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d60e5;
            runtime_gcWriteBarrier2();
            *extraout_R11 = extraout_R8;
            extraout_R11[1] = extraout_R9;
            q = extraout_RAX;
            flow = extraout_RCX;
            lane = extraout_RBX;
            pcVar12 = extraout_RSI;
            pcVar14 = extraout_RDI;
            pcVar15 = extraout_R8;
          }
          pcVar14->next = pcVar15;
          pcVar14 = pcVar6->next;
          pcVar15 = pcVar6->prev;
          if (runtime_writeBarrier._0_4_ != 0) {
            pcVar14 = pcVar6->prev;
            pcVar12 = pcVar6->list;
            *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d6119;
            runtime_gcWriteBarrier5();
            *extraout_R11_00 = extraout_R8_00;
            extraout_R11_00[1] = extraout_R9_00;
            extraout_R11_00[2] = extraout_R10;
            extraout_R11_00[3] = pcVar14;
            extraout_R11_00[4] = pcVar12;
            q = extraout_RAX_00;
            flow = extraout_RCX_00;
            lane = extraout_RBX_00;
            pcVar12 = extraout_RSI_00;
            pcVar14 = extraout_RDI_00;
            pcVar15 = extraout_R8_00;
          }
          pcVar14->prev = pcVar15;
          pcVar6->next = in_XMM15_Qa;
          pcVar6->prev = in_XMM15_Qb;
          pcVar6->list = (container_list_List *)0x0;
          pcVar12->len = pcVar12->len + -1;
        }
        if (runtime_writeBarrier._0_4_ != 0) {
          pcVar6 = flow->acknowledgment;
          *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d6152;
          runtime_gcWriteBarrier1();
          *extraout_R11_01 = pcVar6;
          q = extraout_RAX_01;
          flow = extraout_RCX_01;
          lane = extraout_RBX_01;
        }
        flow->acknowledgment = (container_list_Element *)0x0;
      }
      uVar16 = flow->head;
      uVar1 = (flow->packets).len;
      if ((int)uVar1 <= (int)uVar16) {
        return;
      }
      if (uVar16 < uVar1) {
        pmVar2 = (flow->packets).array;
        ~r0 = (void *)pmVar2[uVar16].data.len;
        pbVar3 = pmVar2[uVar16].data.array;
                    /* Unresolved local var: int ihl@[???]
                       Unresolved local var: int tcpSize@[???] */
        if (~r0 != (void *)0x0) {
          if ((void *)0x9 < ~r0) {
            if (pbVar3[9] != 6) {
              return;
            }
            if ((*(ushort *)(pbVar3 + 6) & 0x3f) != 0 || *(ushort *)(pbVar3 + 6) >> 8 != 0) {
              return;
            }
            uVar16 = (uint)(*pbVar3 & 0xf);
            iVar13 = (uint)(*pbVar3 & 0xf) * 4;
            if ((int)~r0 < iVar13 + 0x14) {
              return;
            }
            if ((void *)(iVar13 + 0xcU) < ~r0) {
              if ((uint)(pbVar3[uVar16 * 4 + 0xc] >> 4) * 4 < 0x14) {
                return;
              }
              if (~r0 != (void *)((uVar16 + (pbVar3[uVar16 * 4 + 0xc] >> 4)) * 4)) {
                return;
              }
              if ((void *)(iVar13 + 0xdU) < ~r0) {
                if ((pbVar3[uVar16 * 4 + 0xd] & 0x3f) == 0x10) {
                  if (lane == 2) {
                    pcVar6 = &(q->extraAcks).root;
                  }
                  else {
                    pcVar6 = &(q->acks).root;
                  }
                  *(main_packetFlow **)((int)register0x00000020 + 0x18) = flow;
                  if (((container_list_Element *)&pcVar6->next)->next ==
                      (container_list_Element *)0x0) {
                    if (runtime_writeBarrier._0_4_ != 0) {
                      *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d6285;
                      runtime_gcWriteBarrier3();
                      *extraout_R11_02 = pcVar6;
                      extraout_R11_02[1] = extraout_RSI_01;
                      extraout_R11_02[2] = extraout_RDI_01;
                      ~r0 = extraout_RDI_01;
                    }
                    ((container_list_Element *)&pcVar6->next)->next = pcVar6;
                    pcVar6->prev = pcVar6;
                    pcVar6[1].next = (container_list_Element *)0x0;
                  }
                  *(container_list_Element **)((int)register0x00000020 + -0x18) = pcVar6;
                  *(container_list_Element **)((int)register0x00000020 + -0x10) = pcVar6->prev;
                  *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d62c5;
                  runtime_mallocgcSmallScanNoHeaderSC5
                            (0x28,(internal_abi_Type *)&DAT_00ab21a8,true,~r0);
                  extraout_RAX_02[3] = (int)&DAT_00a488a8;
                  if (runtime_writeBarrier._0_4_ == 0) {
                    iVar13 = *(int *)((int)register0x00000020 + 0x18);
                    piVar5 = extraout_RAX_02;
                  }
                  else {
                    *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d62e7;
                    runtime_gcWriteBarrier1();
                    iVar13 = *(int *)((int)register0x00000020 + 0x18);
                    *extraout_R11_03 = iVar13;
                    piVar5 = extraout_RAX_03;
                  }
                  piVar5[4] = iVar13;
                  if (runtime_writeBarrier._0_4_ == 0) {
                    piVar7 = *(int **)((int)register0x00000020 + -0x10);
                  }
                  else {
                    *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d6308;
                    runtime_gcWriteBarrier1();
                    piVar7 = *(int **)((int)register0x00000020 + -0x10);
                    *extraout_R11_04 = piVar7;
                    piVar5 = extraout_RAX_04;
                    iVar13 = extraout_RCX_02;
                  }
                  piVar5[1] = (int)piVar7;
                  iVar8 = *piVar7;
                  if (runtime_writeBarrier._0_4_ != 0) {
                    *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d632a;
                    runtime_gcWriteBarrier3();
                    *extraout_R11_05 = extraout_RBX_02;
                    extraout_R11_05[1] = (int)extraout_RAX_05;
                    extraout_R11_05[2] = extraout_RSI_02;
                    piVar5 = extraout_RAX_05;
                    iVar13 = extraout_RCX_03;
                    iVar8 = extraout_RBX_02;
                  }
                  *piVar5 = iVar8;
                  *piVar7 = (int)piVar5;
                  iVar8 = *piVar5;
                  if (runtime_writeBarrier._0_4_ == 0) {
                    iVar9 = *(int *)((int)register0x00000020 + -0x18);
                  }
                  else {
                    *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d635d;
                    runtime_gcWriteBarrier4();
                    *extraout_R11_06 = extraout_RAX_06;
                    extraout_R11_06[1] = extraout_RBX_03;
                    iVar9 = *(int *)((int)register0x00000020 + -0x18);
                    extraout_R11_06[2] = iVar9;
                    extraout_R11_06[3] = extraout_RSI_03;
                    piVar5 = extraout_RAX_06;
                    iVar13 = extraout_RCX_04;
                  }
                  *(int **)(iVar8 + 8) = piVar5;
                  piVar5[2] = iVar9;
                  *(int *)(iVar9 + 0x28) = *(int *)(iVar9 + 0x28) + 1;
                  if (runtime_writeBarrier._0_4_ != 0) {
                    uVar4 = *(undefined8 *)(iVar13 + 0x58);
                    *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d638f;
                    runtime_gcWriteBarrier2();
                    *extraout_R11_07 = extraout_RAX_07;
                    extraout_R11_07[1] = uVar4;
                    piVar5 = extraout_RAX_07;
                    iVar13 = extraout_RCX_05;
                  }
                  *(int **)(iVar13 + 0x58) = piVar5;
                }
                return;
              }
              *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d63ac;
              runtime_panicBounds();
            }
            *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d63b1;
            runtime_panicBounds();
          }
          *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d63b6;
          runtime_panicBounds();
        }
        *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d63bb;
        runtime_panicBounds();
      }
      puVar10 = (undefined1 *)((int)register0x00000020 + -0x38);
      *(undefined8 *)((int)register0x00000020 + -0x40) = 0x6d63c5;
      runtime_panicBounds();
      q = extraout_RAX_08;
      flow = extraout_RCX_06;
      lane = extraout_RBX_04;
    }
    *(main_flowQueue **)(puVar10 + 8) = q;
    *(int *)(puVar10 + 0x10) = lane;
    *(main_packetFlow **)(puVar10 + 0x18) = flow;
    *(undefined8 *)(puVar10 + -8) = 0x6d63da;
    runtime_morestack_noctxt();
    q = *(main_flowQueue **)(puVar10 + 8);
    lane = *(int *)(puVar10 + 0x10);
    flow = *(main_packetFlow **)(puVar10 + 0x18);
    register0x00000020 = (BADSPACEBASE *)puVar10;
    unaff_RBP = puVar11;
  } while( true );
}

